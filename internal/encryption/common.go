// Package encryption protects backup archives with a password.
package encryption

import (
	"bytes"
	"errors"
	"fmt"
	"io"
)

// ageHeader is the line every age file starts with.
const ageHeader = "age-encryption.org/v1\n"

// HeaderLength is the number of bytes at the start of a file that IsEncrypted
// needs to see.
const HeaderLength = len(ageHeader)

// IsEncrypted reports whether header starts an age encrypted file. The format
// starts with a fixed line, so this is an exact check rather than a guess.
// Only the first HeaderLength bytes of a file matter.
func IsEncrypted(header []byte) bool {
	return bytes.HasPrefix(header, []byte(ageHeader))
}

// ReadHeader returns the first HeaderLength bytes of src for IsEncrypted, or
// all of src when it is shorter than that.
func ReadHeader(src io.ReaderAt) ([]byte, error) {
	header := make([]byte, HeaderLength)

	count, err := src.ReadAt(header, 0)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("read header: %w", err)
	}

	return header[:count], nil
}
