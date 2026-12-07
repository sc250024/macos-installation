// Package archive builds and reads the ZIP archives that hold a backup.
package archive

import (
	"fmt"
	"io"
	"io/fs"
	"os"
)

const (
	// defaultFilePerm is given to an extracted file whose archive entry records no mode.
	defaultFilePerm os.FileMode = 0o600
	// extractDirPerm is the mode of the directories created while extracting.
	extractDirPerm os.FileMode = 0o700
)

// validateName reports whether name is a safe archive entry name: slash-separated,
// relative, and free of "." and ".." elements. Both the builder and the reader
// apply it, so an archive this package wrote can always be extracted by it.
func validateName(name string) error {
	if name == "." || !fs.ValidPath(name) {
		return fmt.Errorf("%w: %q", ErrUnsafePath, name)
	}

	return nil
}

// wrapped returns source as seen through wrap, or source itself without one.
func wrapped(source io.Reader, wrap WrapFunc) io.Reader {
	if wrap == nil {
		return source
	}

	return wrap(source)
}
