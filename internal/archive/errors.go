package archive

import "errors"

var (
	// ErrFileNotFound indicates that the archive holds no file with the requested name.
	ErrFileNotFound = errors.New("file not found in archive")
	// ErrNotZip indicates data that is not a ZIP archive.
	ErrNotZip = errors.New("not a ZIP archive")
	// ErrUnsafePath indicates an archive entry whose name could place it outside the extraction directory.
	ErrUnsafePath = errors.New("unsafe path in archive")
)
