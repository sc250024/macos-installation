package archive

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
)

// Open reads the size bytes of src as a ZIP archive. It returns an error
// wrapping ErrNotZip when they are not one. The archive is read from src as its
// files are asked for, so src has to stay open for as long as the Reader is used.
func Open(src io.ReaderAt, size int64) (*Reader, error) {
	reader, err := zip.NewReader(src, size)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNotZip, err)
	}

	return &Reader{reader: reader}, nil
}

// ExtractAll writes every file in the archive beneath destDir, keeping the mode
// and modification time each one was archived with. It refuses an entry whose
// name would place it outside destDir. The contents of the files are read
// through wrap, unless it is nil.
func (r *Reader) ExtractAll(destDir string, wrap WrapFunc) error {
	for _, file := range r.reader.File {
		if file.FileInfo().IsDir() {
			continue
		}

		if err := validateName(file.Name); err != nil {
			return err
		}

		if err := extractFile(file, filepath.Join(destDir, filepath.FromSlash(file.Name)), wrap); err != nil {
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

// Size returns the number of bytes ExtractAll writes: the combined size of the
// files in the archive, as the archive records them.
func (r *Reader) Size() int64 {
	var size int64

	for _, file := range r.reader.File {
		if !file.FileInfo().IsDir() {
			size += int64(file.UncompressedSize64)
		}
	}

	return size
}

// extractFile writes one archive entry to target, reading it through wrap.
func extractFile(file *zip.File, target string, wrap WrapFunc) error {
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

	if _, err := io.Copy(output, wrapped(contents, wrap)); err != nil {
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
