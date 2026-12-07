package filesys

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var errWrite = errors.New("the contents could not be produced")

// entryNames returns the names of everything in dir, hidden files included.
func entryNames(t *testing.T, dir string) []string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read directory %s: %v", dir, err)
	}

	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}

	return names
}

func TestOS_WriteChmodRemove(t *testing.T) {
	files := OS{}
	path := filepath.Join(t.TempDir(), "file.txt")

	if err := files.WriteFile(path, []byte("contents"), 0o600); err != nil {
		t.Fatalf("WriteFile returned an error: %v", err)
	}

	if contents := readFile(t, path); contents != "contents" {
		t.Errorf("WriteFile wrote %q, want %q", contents, "contents")
	}

	if err := files.Chmod(path, 0o400); err != nil {
		t.Fatalf("Chmod returned an error: %v", err)
	}

	info, err := files.Stat(path)
	if err != nil {
		t.Fatalf("Stat returned an error: %v", err)
	}

	if info.Mode().Perm() != 0o400 {
		t.Errorf("mode = %o, want %o", info.Mode().Perm(), 0o400)
	}

	if err := files.Remove(path); err != nil {
		t.Fatalf("Remove returned an error: %v", err)
	}

	if _, err := files.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Stat error after Remove = %v, want one wrapping os.ErrNotExist", err)
	}
}

func TestOS_Open(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file.txt")
	writeFile(t, path, "contents")

	file, err := OS{}.Open(path)
	if err != nil {
		t.Fatalf("Open returned an error: %v", err)
	}

	defer func() { _ = file.Close() }()

	data, err := io.ReadAll(file)
	if err != nil {
		t.Fatalf("read opened file: %v", err)
	}

	if string(data) != "contents" {
		t.Errorf("opened file holds %q, want %q", data, "contents")
	}

	if _, err := (OS{}).Open(path + ".missing"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Open error = %v, want one wrapping os.ErrNotExist", err)
	}
}

func TestOS_WriteAtomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "backup.zip")

	// What is already there is replaced, along with its mode.
	writeFile(t, path, "the previous backup")

	err := OS{}.WriteAtomic(path, 0o600, func(dst io.Writer) error {
		if _, err := io.WriteString(dst, "the new backup"); err != nil {
			return fmt.Errorf("write contents: %w", err)
		}

		return nil
	})
	if err != nil {
		t.Fatalf("WriteAtomic returned an error: %v", err)
	}

	if contents := readFile(t, path); contents != "the new backup" {
		t.Errorf("file holds %q, want %q", contents, "the new backup")
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat file: %v", err)
	}

	if info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %o, want %o", info.Mode().Perm(), 0o600)
	}

	if names := entryNames(t, dir); !slices.Equal(names, []string{"backup.zip"}) {
		t.Errorf("directory holds %v, want only the written file", names)
	}
}

func TestOS_WriteAtomic_FailureLeavesNothingBehind(t *testing.T) {
	tests := []struct {
		name     string
		existing bool
	}{
		{name: "new file", existing: false},
		{name: "existing file", existing: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "backup.zip")

			var want []string

			if tt.existing {
				writeFile(t, path, "the previous backup")

				want = []string{"backup.zip"}
			}

			err := OS{}.WriteAtomic(path, 0o600, func(dst io.Writer) error {
				if _, err := io.WriteString(dst, "half of the new back"); err != nil {
					return fmt.Errorf("write contents: %w", err)
				}

				return errWrite
			})
			if !errors.Is(err, errWrite) {
				t.Errorf("WriteAtomic error = %v, want %v", err, errWrite)
			}

			if names := entryNames(t, dir); !slices.Equal(names, want) {
				t.Errorf("directory holds %v, want %v", names, want)
			}

			if tt.existing && readFile(t, path) != "the previous backup" {
				t.Errorf("the existing file was changed to %q", readFile(t, path))
			}
		})
	}
}

func TestOS_WriteAtomic_MissingDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "backup.zip")

	err := OS{}.WriteAtomic(path, 0o600, func(io.Writer) error { return nil })
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("WriteAtomic error = %v, want one wrapping os.ErrNotExist", err)
	}
}

func TestOS_Directories(t *testing.T) {
	files := OS{}
	root := t.TempDir()
	nested := filepath.Join(root, "a", "b", "c")

	if err := files.MkdirAll(nested, 0o755); err != nil {
		t.Fatalf("MkdirAll returned an error: %v", err)
	}

	temp, err := files.MkdirTemp(root, "prefix-*")
	if err != nil {
		t.Fatalf("MkdirTemp returned an error: %v", err)
	}

	if !strings.HasPrefix(filepath.Base(temp), "prefix-") {
		t.Errorf("temporary directory %q does not use the requested pattern", temp)
	}

	if err := files.RemoveAll(filepath.Join(root, "a")); err != nil {
		t.Fatalf("RemoveAll returned an error: %v", err)
	}

	if _, err := files.Stat(nested); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Stat error after RemoveAll = %v, want one wrapping os.ErrNotExist", err)
	}
}

func TestOS_ErrorsNameThePath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing")

	_, err := OS{}.Open(path)
	if err == nil {
		t.Fatal("Open returned no error for a missing file")
	}

	if !strings.Contains(err.Error(), path) {
		t.Errorf("error %q does not name the path %q", err, path)
	}
}

func TestOS_LookPath(t *testing.T) {
	files := OS{}

	if _, err := files.LookPath("go"); err != nil {
		t.Errorf("LookPath could not find go: %v", err)
	}

	if _, err := files.LookPath("definitely-not-a-real-binary"); err == nil {
		t.Error("LookPath returned no error for a binary that does not exist")
	}
}
