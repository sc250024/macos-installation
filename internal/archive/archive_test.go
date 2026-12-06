package archive

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// writeFile creates a file with the given contents and mode.
func writeFile(t *testing.T, path, contents string, perm os.FileMode) {
	t.Helper()

	if err := os.WriteFile(path, []byte(contents), perm); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}

	if err := os.Chmod(path, perm); err != nil {
		t.Fatalf("chmod %s: %v", path, err)
	}
}

// buildArchive returns an archive holding one file from disk and one from memory.
func buildArchive(t *testing.T) []byte {
	t.Helper()

	source := filepath.Join(t.TempDir(), "key")
	writeFile(t, source, "private key", 0o600)

	builder := NewBuilder()

	if _, err := builder.AddFile("home/.ssh/id_test", source); err != nil {
		t.Fatalf("AddFile returned an error: %v", err)
	}

	if err := builder.AddBytes("manifest.json", []byte(`{"schemaVersion": 1}`)); err != nil {
		t.Fatalf("AddBytes returned an error: %v", err)
	}

	data, err := builder.Bytes()
	if err != nil {
		t.Fatalf("Bytes returned an error: %v", err)
	}

	return data
}

func TestBuilder_AddFileReturnsDigest(t *testing.T) {
	source := filepath.Join(t.TempDir(), "file.txt")
	writeFile(t, source, "some contents", 0o644)

	sum := sha256.Sum256([]byte("some contents"))
	want := hex.EncodeToString(sum[:])

	got, err := NewBuilder().AddFile("home/file.txt", source)
	if err != nil {
		t.Fatalf("AddFile returned an error: %v", err)
	}

	if got != want {
		t.Errorf("AddFile digest = %q, want %q", got, want)
	}
}

func TestBuilder_RejectsUnsafeNames(t *testing.T) {
	source := filepath.Join(t.TempDir(), "file.txt")
	writeFile(t, source, "contents", 0o644)

	for _, name := range []string{"", ".", "/etc/passwd", "../outside", "home/../../outside"} {
		t.Run(name, func(t *testing.T) {
			builder := NewBuilder()

			if _, err := builder.AddFile(name, source); !errors.Is(err, ErrUnsafePath) {
				t.Errorf("AddFile(%q) error = %v, want %v", name, err, ErrUnsafePath)
			}

			if err := builder.AddBytes(name, []byte("data")); !errors.Is(err, ErrUnsafePath) {
				t.Errorf("AddBytes(%q) error = %v, want %v", name, err, ErrUnsafePath)
			}
		})
	}
}

func TestBuilder_AddFileMissingSource(t *testing.T) {
	_, err := NewBuilder().AddFile("home/missing", filepath.Join(t.TempDir(), "missing"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("AddFile error = %v, want one wrapping os.ErrNotExist", err)
	}
}

func TestOpen_NotZip(t *testing.T) {
	if _, err := Open([]byte("this is not a zip file")); !errors.Is(err, ErrNotZip) {
		t.Errorf("Open error = %v, want %v", err, ErrNotZip)
	}
}

func TestReader_NamesAndReadFile(t *testing.T) {
	reader, err := Open(buildArchive(t))
	if err != nil {
		t.Fatalf("Open returned an error: %v", err)
	}

	wantNames := []string{"home/.ssh/id_test", "manifest.json"}
	if got := reader.Names(); !slices.Equal(got, wantNames) {
		t.Errorf("Names = %v, want %v", got, wantNames)
	}

	data, err := reader.ReadFile("manifest.json")
	if err != nil {
		t.Fatalf("ReadFile returned an error: %v", err)
	}

	if string(data) != `{"schemaVersion": 1}` {
		t.Errorf("ReadFile = %q, want the manifest that was added", data)
	}

	if _, err := reader.ReadFile("missing.json"); !errors.Is(err, ErrFileNotFound) {
		t.Errorf("ReadFile error = %v, want %v", err, ErrFileNotFound)
	}
}

func TestReader_ExtractAll(t *testing.T) {
	reader, err := Open(buildArchive(t))
	if err != nil {
		t.Fatalf("Open returned an error: %v", err)
	}

	destDir := t.TempDir()

	if err := reader.ExtractAll(destDir); err != nil {
		t.Fatalf("ExtractAll returned an error: %v", err)
	}

	extracted := filepath.Join(destDir, "home", ".ssh", "id_test")

	data, err := os.ReadFile(extracted)
	if err != nil {
		t.Fatalf("read extracted file: %v", err)
	}

	if string(data) != "private key" {
		t.Errorf("extracted contents = %q, want %q", data, "private key")
	}

	info, err := os.Stat(extracted)
	if err != nil {
		t.Fatalf("stat extracted file: %v", err)
	}

	if info.Mode().Perm() != 0o600 {
		t.Errorf("extracted mode = %o, want %o", info.Mode().Perm(), 0o600)
	}
}

// TestReader_ExtractAllRejectsUnsafeNames builds an archive with the zip package
// directly, because the builder refuses to write such a name in the first place.
func TestReader_ExtractAllRejectsUnsafeNames(t *testing.T) {
	var buffer bytes.Buffer

	writer := zip.NewWriter(&buffer)

	entry, err := writer.Create("../escaped.txt")
	if err != nil {
		t.Fatalf("create entry: %v", err)
	}

	if _, err := entry.Write([]byte("escaped")); err != nil {
		t.Fatalf("write entry: %v", err)
	}

	if err := writer.Close(); err != nil {
		t.Fatalf("close archive: %v", err)
	}

	reader, err := Open(buffer.Bytes())
	if err != nil {
		t.Fatalf("Open returned an error: %v", err)
	}

	root := t.TempDir()
	destDir := filepath.Join(root, "dest")

	if err := reader.ExtractAll(destDir); !errors.Is(err, ErrUnsafePath) {
		t.Errorf("ExtractAll error = %v, want %v", err, ErrUnsafePath)
	}

	if _, err := os.Stat(filepath.Join(root, "escaped.txt")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("an entry escaped the extraction directory: %v", err)
	}
}
