package archive

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

var errInterrupted = errors.New("interrupted")

// countingWrap returns a WrapFunc that adds every byte read through it to count.
func countingWrap(count *int64) WrapFunc {
	return func(source io.Reader) io.Reader {
		return io.TeeReader(source, writerFunc(func(data []byte) (int, error) {
			*count += int64(len(data))

			return len(data), nil
		}))
	}
}

// failingWrap is a WrapFunc whose readers fail, as those of an interrupted
// command do.
func failingWrap(_ io.Reader) io.Reader {
	return readerFunc(func([]byte) (int, error) { return 0, errInterrupted })
}

// readerFunc adapts a function to an io.Reader.
type readerFunc func(buffer []byte) (int, error)

func (f readerFunc) Read(buffer []byte) (int, error) { return f(buffer) }

// writerFunc adapts a function to an io.Writer.
type writerFunc func(data []byte) (int, error)

func (f writerFunc) Write(data []byte) (int, error) { return f(data) }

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

	var buffer bytes.Buffer

	builder := NewBuilder(&buffer)

	if _, err := builder.AddFile("home/.ssh/id_test", source, nil); err != nil {
		t.Fatalf("AddFile returned an error: %v", err)
	}

	if err := builder.AddBytes("manifest.json", []byte(`{"schemaVersion": 1}`)); err != nil {
		t.Fatalf("AddBytes returned an error: %v", err)
	}

	if err := builder.Close(); err != nil {
		t.Fatalf("Close returned an error: %v", err)
	}

	return buffer.Bytes()
}

// open reads data as an archive.
func open(t *testing.T, data []byte) *Reader {
	t.Helper()

	reader, err := Open(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("Open returned an error: %v", err)
	}

	return reader
}

func TestBuilder_AddFileReturnsDigest(t *testing.T) {
	source := filepath.Join(t.TempDir(), "file.txt")
	writeFile(t, source, "some contents", 0o644)

	sum := sha256.Sum256([]byte("some contents"))
	want := hex.EncodeToString(sum[:])

	got, err := NewBuilder(io.Discard).AddFile("home/file.txt", source, nil)
	if err != nil {
		t.Fatalf("AddFile returned an error: %v", err)
	}

	if got != want {
		t.Errorf("AddFile digest = %q, want %q", got, want)
	}
}

func TestBuilder_AddFileReadsThroughWrap(t *testing.T) {
	source := filepath.Join(t.TempDir(), "file.txt")
	writeFile(t, source, "some contents", 0o644)

	var count int64

	if _, err := NewBuilder(io.Discard).AddFile("home/file.txt", source, countingWrap(&count)); err != nil {
		t.Fatalf("AddFile returned an error: %v", err)
	}

	if want := int64(len("some contents")); count != want {
		t.Errorf("%d bytes were read through the wrapper, want %d", count, want)
	}

	if _, err := NewBuilder(io.Discard).AddFile("home/file.txt", source, failingWrap); !errors.Is(err, errInterrupted) {
		t.Errorf("AddFile error = %v, want %v", err, errInterrupted)
	}
}

func TestBuilder_RejectsUnsafeNames(t *testing.T) {
	source := filepath.Join(t.TempDir(), "file.txt")
	writeFile(t, source, "contents", 0o644)

	for _, name := range []string{"", ".", "/etc/passwd", "../outside", "home/../../outside"} {
		t.Run(name, func(t *testing.T) {
			builder := NewBuilder(io.Discard)

			if _, err := builder.AddFile(name, source, nil); !errors.Is(err, ErrUnsafePath) {
				t.Errorf("AddFile(%q) error = %v, want %v", name, err, ErrUnsafePath)
			}

			if err := builder.AddBytes(name, []byte("data")); !errors.Is(err, ErrUnsafePath) {
				t.Errorf("AddBytes(%q) error = %v, want %v", name, err, ErrUnsafePath)
			}
		})
	}
}

func TestBuilder_AddFileMissingSource(t *testing.T) {
	_, err := NewBuilder(io.Discard).AddFile("home/missing", filepath.Join(t.TempDir(), "missing"), nil)
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("AddFile error = %v, want one wrapping os.ErrNotExist", err)
	}
}

func TestOpen_NotZip(t *testing.T) {
	data := []byte("this is not a zip file")

	if _, err := Open(bytes.NewReader(data), int64(len(data))); !errors.Is(err, ErrNotZip) {
		t.Errorf("Open error = %v, want %v", err, ErrNotZip)
	}
}

func TestReader_NamesAndReadFile(t *testing.T) {
	reader := open(t, buildArchive(t))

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
	reader := open(t, buildArchive(t))
	destDir := t.TempDir()

	if err := reader.ExtractAll(destDir, nil); err != nil {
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

func TestReader_ExtractAllReadsThroughWrap(t *testing.T) {
	reader := open(t, buildArchive(t))

	var count int64

	if err := reader.ExtractAll(t.TempDir(), countingWrap(&count)); err != nil {
		t.Fatalf("ExtractAll returned an error: %v", err)
	}

	// Size announces what an extraction goes on to read.
	if want := int64(len("private key") + len(`{"schemaVersion": 1}`)); count != want || reader.Size() != want {
		t.Errorf("%d bytes were read through the wrapper and Size = %d, want %d for both", count, reader.Size(), want)
	}

	if err := reader.ExtractAll(t.TempDir(), failingWrap); !errors.Is(err, errInterrupted) {
		t.Errorf("ExtractAll error = %v, want %v", err, errInterrupted)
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

	reader := open(t, buffer.Bytes())

	root := t.TempDir()
	destDir := filepath.Join(root, "dest")

	if err := reader.ExtractAll(destDir, nil); !errors.Is(err, ErrUnsafePath) {
		t.Errorf("ExtractAll error = %v, want %v", err, ErrUnsafePath)
	}

	if _, err := os.Stat(filepath.Join(root, "escaped.txt")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("an entry escaped the extraction directory: %v", err)
	}
}
