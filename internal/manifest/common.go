package manifest

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"github.com/sc250024/macos-installation/internal/constants"
)

// NewLocation describes the absolute path absPath relative to homeDir when it
// lies inside it, and relative to the filesystem root otherwise.
//
// The same mapping is used for a backup location and for every file beneath it,
// so the archive path of a file always starts with the archive path of the
// location it belongs to.
func NewLocation(absPath, homeDir string) (Location, error) {
	if !filepath.IsAbs(absPath) {
		return Location{}, fmt.Errorf("%w: %s", ErrLocationNotAbsolute, absPath)
	}

	cleaned := filepath.Clean(absPath)

	relative, err := filepath.Rel(homeDir, cleaned)
	if err == nil && relative == "." {
		return Location{}, fmt.Errorf("%w: %s", ErrLocationIsHomeDir, absPath)
	}

	if err == nil && filepath.IsLocal(relative) {
		return Location{Base: constants.ArchiveHomePrefix, Path: filepath.ToSlash(relative)}, nil
	}

	fromRoot := strings.TrimPrefix(filepath.ToSlash(cleaned), "/")
	if fromRoot == "" {
		return Location{}, fmt.Errorf("%w: %s", ErrLocationIsRoot, absPath)
	}

	return Location{Base: constants.ArchiveRootPrefix, Path: fromRoot}, nil
}

// ArchivePath returns the slash-separated path the location is stored under in a backup archive.
func (l Location) ArchivePath() string {
	return path.Join(l.Base, l.Path)
}

// RestorePath returns the absolute path the location is restored to, for a user
// whose home directory is homeDir.
func (l Location) RestorePath(homeDir string) string {
	if l.Base == constants.ArchiveHomePrefix {
		return filepath.Join(homeDir, filepath.FromSlash(l.Path))
	}

	return filepath.Join(string(filepath.Separator), filepath.FromSlash(l.Path))
}

// Validate reports whether the location can be restored safely. It rejects an
// unknown base, and any path that could escape that base.
func (l Location) Validate() error {
	if l.Base != constants.ArchiveHomePrefix && l.Base != constants.ArchiveRootPrefix {
		return fmt.Errorf("%w: unknown base %q", ErrInvalidLocation, l.Base)
	}

	if l.Path == "" || l.Path == "." || !filepath.IsLocal(filepath.FromSlash(l.Path)) {
		return fmt.Errorf("%w: unsafe path %q", ErrInvalidLocation, l.Path)
	}

	return nil
}
