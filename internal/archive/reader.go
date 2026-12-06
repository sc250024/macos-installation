package archive

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
)

// Open reads data as a ZIP archive. It returns an error wrapping ErrNotZip when
// data is not one.
func Open(data []byte) (*Reader, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNotZip, err)
	}

	return &Reader{reader: reader}, nil
}

// ExtractAll writes every file in the archive beneath destDir, keeping the mode
// and modification time each one was archived with. It refuses an entry whose
// name would place it outside destDir.
func (r *Reader) ExtractAll(destDir string) error {
	for _, file := range r.reader.File {
		if file.FileInfo().IsDir() {
			continue
		}

		if err := validateName(file.Name); err != nil {
			return err
		}

		if err := extractFile(file, filepath.Join(destDir, filepath.FromSlash(file.Name))); err != nil {
			return err
		}
	}

	return nil
}

// Names returns the name of every file in the archive, in the order they were added.
func (r *Reader) Names() []string {
	names := make([]string, 0, len(r.reader.File))
	for _, file := range r.reader.File {
		names = append(names, file.Name)
	}

	return names
}

// ReadFile returns the contents of the archived file called name. It returns an
// error wrapping ErrFileNotFound when there is none.
func (r *Reader) ReadFile(name string) ([]byte, error) {
	index := slices.IndexFunc(r.reader.File, func(file *zip.File) bool { return file.Name == name })
	if index < 0 {
		return nil, fmt.Errorf("%w: %s", ErrFileNotFound, name)
	}

	contents, err := r.reader.File[index].Open()
	if err != nil {
		return nil, fmt.Errorf("open archive entry %s: %w", name, err)
	}

	defer func() { _ = contents.Close() }()

	data, err := io.ReadAll(contents)
	if err != nil {
		return nil, fmt.Errorf("read archive entry %s: %w", name, err)
	}

	return data, nil
}

// extractFile writes one archive entry to target.
func extractFile(file *zip.File, target string) error {
	if err := os.MkdirAll(filepath.Dir(target), extractDirPerm); err != nil {
		return fmt.Errorf("mkdir %s: %w", filepath.Dir(target), err)
	}

	perm := file.Mode().Perm()
	if perm == 0 {
		perm = defaultFilePerm
	}

	contents, err := file.Open()
	if err != nil {
		return fmt.Errorf("open archive entry %s: %w", file.Name, err)
	}

	defer func() { _ = contents.Close() }()

	output, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
	if err != nil {
		return fmt.Errorf("create %s: %w", target, err)
	}

	if _, err := io.Copy(output, contents); err != nil {
		_ = output.Close()

		return fmt.Errorf("extract %s: %w", file.Name, err)
	}

	if err := output.Close(); err != nil {
		return fmt.Errorf("close %s: %w", target, err)
	}

	// The mode given to OpenFile is filtered by the umask, so it is set again.
	if err := os.Chmod(target, perm); err != nil {
		return fmt.Errorf("chmod %s: %w", target, err)
	}

	if err := os.Chtimes(target, file.Modified, file.Modified); err != nil {
		return fmt.Errorf("set modification time of %s: %w", target, err)
	}

	return nil
}
