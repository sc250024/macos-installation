package filesys

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

// Chmod changes the mode of the file at path.
func (OS) Chmod(path string, perm os.FileMode) error {
	if err := os.Chmod(path, perm); err != nil {
		return fmt.Errorf("chmod %s: %w", path, err)
	}

	return nil
}

// LookPath returns the location of the executable name on PATH.
func (OS) LookPath(name string) (string, error) {
	path, err := exec.LookPath(name)
	if err != nil {
		return "", fmt.Errorf("look path %s: %w", name, err)
	}

	return path, nil
}

// MkdirAll creates path along with any missing parents.
func (OS) MkdirAll(path string, perm os.FileMode) error {
	if err := os.MkdirAll(path, perm); err != nil {
		return fmt.Errorf("mkdir %s: %w", path, err)
	}

	return nil
}

// MkdirTemp creates a new temporary directory and returns its path.
func (OS) MkdirTemp(dir, pattern string) (string, error) {
	path, err := os.MkdirTemp(dir, pattern)
	if err != nil {
		return "", fmt.Errorf("create temporary directory: %w", err)
	}

	return path, nil
}

// Open opens the file at path for reading.
func (OS) Open(path string) (*os.File, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}

	return file, nil
}

// Remove deletes the file or empty directory at path.
func (OS) Remove(path string) error {
	if err := os.Remove(path); err != nil {
		return fmt.Errorf("remove %s: %w", path, err)
	}

	return nil
}

// RemoveAll deletes path and everything beneath it.
func (OS) RemoveAll(path string) error {
	if err := os.RemoveAll(path); err != nil {
		return fmt.Errorf("remove %s: %w", path, err)
	}

	return nil
}

// Stat returns the FileInfo for path.
func (OS) Stat(path string) (os.FileInfo, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("stat %s: %w", path, err)
	}

	return info, nil
}

// WriteAtomic creates the file at path with the mode perm, and has write
// produce its contents. They go to a temporary file beside path, which only
// takes the place of path once all of them have been written. A failure
// therefore leaves path as it was, and nothing else behind.
func (OS) WriteAtomic(path string, perm os.FileMode, write func(io.Writer) error) error {
	temp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+tempFileInfix+"*")
	if err != nil {
		return fmt.Errorf("create temporary file for %s: %w", path, err)
	}

	if err := fillAndRename(temp, path, perm, write); err != nil {
		// Closing a second time fails, which does not matter here.
		_ = temp.Close()
		_ = os.Remove(temp.Name())

		return err
	}

	return nil
}

// WriteFile writes data to path, creating it with perm when it does not exist.
func (OS) WriteFile(path string, data []byte, perm os.FileMode) error {
	if err := os.WriteFile(path, data, perm); err != nil {
		return fmt.Errorf("write file %s: %w", path, err)
	}

	return nil
}
