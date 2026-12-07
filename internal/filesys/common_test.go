package filesys

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// writeFile creates a file with the given contents, along with its parent directories.
func writeFile(t *testing.T, path, contents string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create parent of %s: %v", path, err)
	}

	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// readFile returns the contents of the file at path.
func readFile(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	return string(data)
}

func TestFileSHA256(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file.txt")
	writeFile(t, path, "some contents")

	sum := sha256.Sum256([]byte("some contents"))
	want := hex.EncodeToString(sum[:])

	got, err := FileSHA256(path)
	if err != nil {
		t.Fatalf("FileSHA256 returned an error: %v", err)
	}

	if got != want {
		t.Errorf("FileSHA256 = %q, want %q", got, want)
	}
}

func TestFileSHA256_MissingFile(t *testing.T) {
	_, err := FileSHA256(filepath.Join(t.TempDir(), "missing"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("FileSHA256 error = %v, want one wrapping os.ErrNotExist", err)
	}
}

func TestRecursiveFileList(t *testing.T) {
	root := t.TempDir()

	single := filepath.Join(root, "single.txt")
	writeFile(t, single, "single")

	dir := filepath.Join(root, "dir")
	writeFile(t, filepath.Join(dir, "a.txt"), "a")
	writeFile(t, filepath.Join(dir, "sub", "b.txt"), "b")

	// A link to a file is listed; a link to nothing is not.
	if err := os.Symlink(single, filepath.Join(dir, "link.txt")); err != nil {
		t.Fatalf("create symlink: %v", err)
	}

	if err := os.Symlink(filepath.Join(root, "nowhere"), filepath.Join(dir, "broken.txt")); err != nil {
		t.Fatalf("create broken symlink: %v", err)
	}

	got, err := RecursiveFileList([]string{single, dir, filepath.Join(root, "missing")})
	if err != nil {
		t.Fatalf("RecursiveFileList returned an error: %v", err)
	}

	want := []string{
		single,
		filepath.Join(dir, "a.txt"),
		filepath.Join(dir, "link.txt"),
		filepath.Join(dir, "sub", "b.txt"),
	}

	if !slices.Equal(got, want) {
		t.Errorf("RecursiveFileList = %v, want %v", got, want)
	}
}

func TestTotalSize(t *testing.T) {
	root := t.TempDir()

	first := filepath.Join(root, "first.txt")
	writeFile(t, first, "12345")

	second := filepath.Join(root, "second.txt")
	writeFile(t, second, "123")

	// A link is read as the file it points to, so it counts for that size.
	link := filepath.Join(root, "link.txt")
	if err := os.Symlink(first, link); err != nil {
		t.Fatalf("create symlink: %v", err)
	}

	got, err := TotalSize([]string{first, second, link})
	if err != nil {
		t.Fatalf("TotalSize returned an error: %v", err)
	}

	if got != 13 {
		t.Errorf("TotalSize = %d, want 13", got)
	}

	if _, err := TotalSize([]string{filepath.Join(root, "missing")}); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("TotalSize error = %v, want one wrapping os.ErrNotExist", err)
	}
}

func TestCreateBackupCopy_File(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file.txt")
	writeFile(t, path, "original")

	got, err := CreateBackupCopy(path, "test")
	if err != nil {
		t.Fatalf("CreateBackupCopy returned an error: %v", err)
	}

	if want := path + "_test"; got != want {
		t.Errorf("CreateBackupCopy = %q, want %q", got, want)
	}

	if contents := readFile(t, got); contents != "original" {
		t.Errorf("backup contents = %q, want %q", contents, "original")
	}
}

func TestCreateBackupCopy_Directory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "dir")
	writeFile(t, filepath.Join(dir, "a.txt"), "a")
	writeFile(t, filepath.Join(dir, "sub", "b.txt"), "b")

	got, err := CreateBackupCopy(dir, "2026-01-02")
	if err != nil {
		t.Fatalf("CreateBackupCopy returned an error: %v", err)
	}

	if contents := readFile(t, filepath.Join(got, "a.txt")); contents != "a" {
		t.Errorf("a.txt contents = %q, want %q", contents, "a")
	}

	if contents := readFile(t, filepath.Join(got, "sub", "b.txt")); contents != "b" {
		t.Errorf("sub/b.txt contents = %q, want %q", contents, "b")
	}
}

func TestCreateBackupCopy_MissingPath(t *testing.T) {
	_, err := CreateBackupCopy(filepath.Join(t.TempDir(), "missing"), "test")
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("CreateBackupCopy error = %v, want one wrapping os.ErrNotExist", err)
	}
}

func TestCopyFile_PreservesMode(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "key")
	dst := filepath.Join(root, "key-copy")

	writeFile(t, src, "secret")

	if err := os.Chmod(src, 0o600); err != nil {
		t.Fatalf("chmod: %v", err)
	}

	if err := CopyFile(src, dst); err != nil {
		t.Fatalf("CopyFile returned an error: %v", err)
	}

	info, err := os.Stat(dst)
	if err != nil {
		t.Fatalf("stat copy: %v", err)
	}

	if info.Mode().Perm() != 0o600 {
		t.Errorf("copy mode = %o, want %o", info.Mode().Perm(), 0o600)
	}
}

func TestCopyDir_PreservesSymlinks(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "src")
	dst := filepath.Join(root, "dst")

	writeFile(t, filepath.Join(src, "real.txt"), "real")

	if err := os.Symlink("real.txt", filepath.Join(src, "link.txt")); err != nil {
		t.Fatalf("create symlink: %v", err)
	}

	if err := CopyDir(src, dst); err != nil {
		t.Fatalf("CopyDir returned an error: %v", err)
	}

	link, err := os.Readlink(filepath.Join(dst, "link.txt"))
	if err != nil {
		t.Fatalf("read copied link: %v", err)
	}

	if link != "real.txt" {
		t.Errorf("copied link points to %q, want %q", link, "real.txt")
	}
}

func TestMovePath(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "src")
	dst := filepath.Join(root, "dst")

	writeFile(t, filepath.Join(src, "a.txt"), "a")

	if err := MovePath(src, dst); err != nil {
		t.Fatalf("MovePath returned an error: %v", err)
	}

	if _, err := os.Stat(src); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("source still exists after the move: %v", err)
	}

	if contents := readFile(t, filepath.Join(dst, "a.txt")); contents != "a" {
		t.Errorf("moved contents = %q, want %q", contents, "a")
	}
}

func TestPathType(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "file.txt")
	writeFile(t, file, "contents")

	fileInfo, err := os.Stat(file)
	if err != nil {
		t.Fatalf("stat file: %v", err)
	}

	dirInfo, err := os.Stat(root)
	if err != nil {
		t.Fatalf("stat directory: %v", err)
	}

	tests := []struct {
		name string
		info os.FileInfo
		want string
	}{
		{name: "file", info: fileInfo, want: PathTypeFile},
		{name: "directory", info: dirInfo, want: PathTypeDirectory},
		{name: "missing", info: nil, want: PathTypeUnknown},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PathType(tt.info); got != tt.want {
				t.Errorf("PathType = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGetUserHomeDir(t *testing.T) {
	t.Setenv("HOME", "/somewhere/else")

	if got := GetUserHomeDir(); got != "/somewhere/else" {
		t.Errorf("GetUserHomeDir = %q, want %q", got, "/somewhere/else")
	}
}

func TestGetCurrentUser(t *testing.T) {
	if got := GetCurrentUser(); got == "" {
		t.Error("GetCurrentUser returned an empty name")
	}
}
