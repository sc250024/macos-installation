package archive

import (
	"archive/zip"
	"bytes"
)

// Builder assembles a ZIP archive in memory.
type Builder struct {
	buffer *bytes.Buffer
	writer *zip.Writer
}

// Reader reads a ZIP archive held in memory.
type Reader struct {
	reader *zip.Reader
}
