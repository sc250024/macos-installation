// Package filesys provides filesystem helpers used throughout the CLI.
package filesys

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/user"
	"path/filepath"
	"syscall"
)

const (
	// PathTypeDirectory describes a directory.
	PathTypeDirectory = "Directory"
	// PathTypeFile describes a regular file.
	PathTypeFile = "File"
	// PathTypeUnknown describes a path that is missing, or is neither a file nor a directory.
	PathTypeUnknown = "N/A"

	// ownerAccess is granted on every copied directory, so that a read-only source
	// directory can still be filled.
	ownerAccess os.FileMode = 0o700
	// tempFileInfix sits between the name of a file that is being written and
	// the random ending of the temporary file that holds its contents meanwhile.
	tempFileInfix = ".tmp-"
	// unknownUser is reported when the current user cannot be determined.
	unknownUser = "unknown"
)

// CopyDir copies the directory tree at src to dst, merging into dst when it already exists.
func CopyDir(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return fmt.Errorf("stat %s: %w", src, err)
	}

	if err := os.MkdirAll(dst, info.Mode().Perm()|ownerAccess); err != nil {
		return fmt.Errorf("mkdir %s: %w", dst, err)
	}

	entries, err := os.ReadDir(src)
	if err != nil {
		return fmt.Errorf("read directory %s: %w", src, err)
	}

	for _, entry := range entries {
		if err := copyEntry(entry, src, dst); err != nil {
			return err
		}
	}

	return nil
}

// CopyFile copies the regular file at src to dst, replacing dst when it already
// exists. The mode and modification time of src are preserved.
func CopyFile(src, dst string) error {
	source, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("open %s: %w", src, err)
	}

	defer func() { _ = source.Close() }()

	info, err := source.Stat()
	if err != nil {
		return fmt.Errorf("stat %s: %w", src, err)
	}

	// Removing first means a read-only destination left by an earlier copy does
	// not block this one.
	if err := os.Remove(dst); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove %s: %w", dst, err)
	}

	target, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, info.Mode().Perm())
	if err != nil {
		return fmt.Errorf("create %s: %w", dst, err)
	}

	if _, err := io.Copy(target, source); err != nil {
		_ = target.Close()

		return fmt.Errorf("copy %s to %s: %w", src, dst, err)
	}

	if err := target.Close(); err != nil {
		return fmt.Errorf("close %s: %w", dst, err)
	}

	// The mode given to OpenFile is filtered by the umask, so it is set again.
	if err := os.Chmod(dst, info.Mode().Perm()); err != nil {
		return fmt.Errorf("chmod %s: %w", dst, err)
	}

	if err := os.Chtimes(dst, info.ModTime(), info.ModTime()); err != nil {
		return fmt.Errorf("set modification time of %s: %w", dst, err)
	}

	return nil
}

// CreateBackupCopy copies the file or directory at path to "<path>_<suffix>" and
// returns the path of the copy.
func CreateBackupCopy(path, suffix string) (string, error) {
	backupPath := path + "_" + suffix

	if err := copyPath(path, backupPath); err != nil {
		return "", err
	}

	return backupPath, nil
}

// FileSHA256 returns the hex-encoded SHA-256 digest of the file at path.
func FileSHA256(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open %s: %w", path, err)
	}

	defer func() { _ = file.Close() }()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return "", fmt.Errorf("hash %s: %w", path, err)
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}

// GetCurrentUser returns the name of the user running the process. When it
// cannot be determined, it returns "unknown".
func GetCurrentUser() string {
	current, err := user.Current()
	if err == nil && current.Username != "" {
		return current.Username
	}

	if name := os.Getenv("USER"); name != "" {
		return name
	}

	return unknownUser
}

// GetUserHomeDir returns the user's home directory as a string.
// If the home directory cannot be determined, it returns "~" as a fallback.
func GetUserHomeDir() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "~" // fallback if we can't get home directory
	}

	return homeDir
}

// MovePath moves the file or directory at src to dst. When the two are on
// different filesystems, where a rename is impossible, it copies src and then
// removes it.
func MovePath(src, dst string) error {
	err := os.Rename(src, dst)
	if err == nil {
		return nil
	}

	if !errors.Is(err, syscall.EXDEV) {
		return fmt.Errorf("move %s to %s: %w", src, dst, err)
	}

	if err := copyPath(src, dst); err != nil {
		return err
	}

	if err := os.RemoveAll(src); err != nil {
		return fmt.Errorf("remove %s: %w", src, err)
	}

	return nil
}

// PathType describes what info refers to: a file, a directory, or neither. A nil
// info, which is what a missing path yields, is reported as neither.
func PathType(info os.FileInfo) string {
	switch {
	case info == nil:
		return PathTypeUnknown
	case info.IsDir():
		return PathTypeDirectory
	case info.Mode().IsRegular():
		return PathTypeFile
	default:
		return PathTypeUnknown
	}
}

// RecursiveFileList returns every regular file found at locations. A location
// that is a file is returned as is, a directory is searched recursively, and a
// location that does not exist is skipped.
//
// Symbolic links to files are returned, since their contents can be read, but
// symbolic links to directories are not followed. Sockets, pipes and devices are
// skipped.
func RecursiveFileList(locations []string) ([]string, error) {
	var files []string

	for _, location := range locations {
		info, err := os.Stat(location)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}

		if err != nil {
			return nil, fmt.Errorf("stat %s: %w", location, err)
		}

		if info.Mode().IsRegular() {
			files = append(files, location)

			continue
		}

		if !info.IsDir() {
			continue
		}

		found, err := listDir(location)
		if err != nil {
			return nil, err
		}

		files = append(files, found...)
	}

	return files, nil
}

// TotalSize returns the combined size in bytes of files. A symbolic link counts
// for the size of the file it points to, which is what reading it yields.
func TotalSize(files []string) (int64, error) {
	var total int64

	for _, file := range files {
		info, err := os.Stat(file)
		if err != nil {
			return 0, fmt.Errorf("stat %s: %w", file, err)
		}

		total += info.Size()
	}

	return total, nil
}

// copyEntry copies one directory entry from srcDir into dstDir.
func copyEntry(entry fs.DirEntry, srcDir, dstDir string) error {
	source := filepath.Join(srcDir, entry.Name())
	target := filepath.Join(dstDir, entry.Name())

	switch {
	case entry.IsDir():
		return CopyDir(source, target)
	case entry.Type()&fs.ModeSymlink != 0:
		return copySymlink(source, target)
	case entry.Type().IsRegular():
		return CopyFile(source, target)
	default:
		// Sockets, pipes and devices cannot be copied meaningfully.
		return nil
	}
}

// copyPath copies the file or directory at src to dst.
func copyPath(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return fmt.Errorf("stat %s: %w", src, err)
	}

	switch {
	case info.Mode().IsRegular():
		return CopyFile(src, dst)
	case info.IsDir():
		return CopyDir(src, dst)
	default:
		return fmt.Errorf("%w: %s", ErrNotFileOrDir, src)
	}
}

// copySymlink recreates the symbolic link at src as dst, replacing dst when it already exists.
func copySymlink(src, dst string) error {
	link, err := os.Readlink(src)
	if err != nil {
		return fmt.Errorf("read link %s: %w", src, err)
	}

	if err := os.Remove(dst); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove %s: %w", dst, err)
	}

	if err := os.Symlink(link, dst); err != nil {
		return fmt.Errorf("create link %s: %w", dst, err)
	}

	return nil
}

// fillAndRename has write produce the contents of temp, and then renames temp
// to path with the mode perm.
func fillAndRename(temp *os.File, path string, perm os.FileMode, write func(io.Writer) error) error {
	if err := write(temp); err != nil {
		return err
	}

	// Without this, a crash shortly after the rename could leave an empty file
	// under the final name.
	if err := temp.Sync(); err != nil {
		return fmt.Errorf("sync %s: %w", temp.Name(), err)
	}

	// A temporary file is created for its owner only, whatever perm is.
	if err := temp.Chmod(perm); err != nil {
		return fmt.Errorf("chmod %s: %w", temp.Name(), err)
	}

	if err := temp.Close(); err != nil {
		return fmt.Errorf("close %s: %w", temp.Name(), err)
	}

	if err := os.Rename(temp.Name(), path); err != nil {
		return fmt.Errorf("rename %s to %s: %w", temp.Name(), path, err)
	}

	return nil
}

// isRegularFile reports whether path, after following symbolic links, is a regular file.
func isRegularFile(path string) bool {
	info, err := os.Stat(path)

	return err == nil && info.Mode().IsRegular()
}

// listDir returns every regular file beneath dir, in lexical order.
func listDir(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read directory %s: %w", dir, err)
	}

	var files []string

	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())

		switch {
		case entry.IsDir():
			found, err := listDir(path)
			if err != nil {
				return nil, err
			}

			files = append(files, found...)
		case entry.Type().IsRegular():
			files = append(files, path)
		case entry.Type()&fs.ModeSymlink != 0 && isRegularFile(path):
			files = append(files, path)
		}
	}

	return files, nil
}
