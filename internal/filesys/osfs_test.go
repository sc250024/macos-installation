package filesys

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOS_WriteReadRemove(t *testing.T) {
	files := OS{}
	path := filepath.Join(t.TempDir(), "file.txt")

	if err := files.WriteFile(path, []byte("contents"), 0o600); err != nil {
		t.Fatalf("WriteFile returned an error: %v", err)
	}

	data, err := files.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile returned an error: %v", err)
	}

	if string(data) != "contents" {
		t.Errorf("ReadFile = %q, want %q", data, "contents")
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

	_, err := OS{}.ReadFile(path)
	if err == nil {
		t.Fatal("ReadFile returned no error for a missing file")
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
