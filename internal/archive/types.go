package archive

import (
	"archive/zip"
	"io"
)

// Builder assembles a ZIP archive, writing it out as files are added to it.
type Builder struct {
	writer *zip.Writer
}

// Reader reads a ZIP archive.
type Reader struct {
	reader *zip.Reader
}

// WrapFunc returns a reader that stands in for the one it is given. A caller
// passes one to see, or to interrupt, the contents of the files as they are
// archived or extracted.
type WrapFunc func(source io.Reader) io.Reader
