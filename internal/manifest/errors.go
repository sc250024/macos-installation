package manifest

import "errors"

var (
	// ErrInvalidLocation indicates a manifest location with an unknown base or an unsafe path.
	ErrInvalidLocation = errors.New("invalid backup location")
	// ErrLocationIsHomeDir indicates an attempt to back up the home directory itself.
	ErrLocationIsHomeDir = errors.New("the home directory itself cannot be a backup location")
	// ErrLocationIsRoot indicates an attempt to back up the filesystem root.
	ErrLocationIsRoot = errors.New("the filesystem root cannot be a backup location")
	// ErrLocationNotAbsolute indicates a backup location that is not an absolute path.
	ErrLocationNotAbsolute = errors.New("backup location is not an absolute path")
	// ErrUnsupportedSchemaVersion indicates a manifest written with a schema this version cannot read.
	ErrUnsupportedSchemaVersion = errors.New("unsupported manifest schema version")
)
