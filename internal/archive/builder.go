package archive

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
)

// NewBuilder returns a builder of an empty archive that is written to dst.
func NewBuilder(dst io.Writer) *Builder {
	return &Builder{writer: zip.NewWriter(dst)}
}

// AddBytes stores data in the archive under name.
func (b *Builder) AddBytes(name string, data []byte) error {
	if err := validateName(name); err != nil {
		return err
	}

	entry, err := b.writer.Create(name)
	if err != nil {
		return fmt.Errorf("create archive entry %s: %w", name, err)
	}

	if _, err := entry.Write(data); err != nil {
		return fmt.Errorf("write archive entry %s: %w", name, err)
	}

	return nil
}

// AddFile stores the file at source in the archive under name, keeping its mode
// and modification time, and returns the hex-encoded SHA-256 digest of its
// contents. The contents are read through wrap, unless it is nil.
//
// The digest is computed from the same bytes that are archived, in one pass. A
// file that changes while a backup runs, as a shell history file does, therefore
// still matches its recorded digest.
func (b *Builder) AddFile(name, source string, wrap WrapFunc) (string, error) {
	if err := validateName(name); err != nil {
		return "", err
	}

	file, err := os.Open(source)
	if err != nil {
		return "", fmt.Errorf("open %s: %w", source, err)
	}

	defer func() { _ = file.Close() }()

	info, err := file.Stat()
	if err != nil {
		return "", fmt.Errorf("stat %s: %w", source, err)
	}

	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return "", fmt.Errorf("describe %s: %w", source, err)
	}

	header.Name = name
	header.Method = zip.Deflate

	entry, err := b.writer.CreateHeader(header)
	if err != nil {
		return "", fmt.Errorf("create archive entry %s: %w", name, err)
	}

	hasher := sha256.New()
	if _, err := io.Copy(io.MultiWriter(entry, hasher), wrapped(file, wrap)); err != nil {
		return "", fmt.Errorf("archive %s: %w", source, err)
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}

// Close finishes the archive. The builder cannot be added to afterwards. It
// does not close the writer the archive is written to.
func (b *Builder) Close() error {
	if err := b.writer.Close(); err != nil {
		return fmt.Errorf("finish archive: %w", err)
	}

	return nil
}
