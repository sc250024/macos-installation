package backup

import "errors"

var (
	// ErrBackupFileRequired indicates that no backup file path was given.
	ErrBackupFileRequired = errors.New("a backup file is required")
	// ErrLocationNotFound indicates an extra location that does not exist.
	ErrLocationNotFound = errors.New("extra location does not exist")
	// ErrNoLocations indicates that none of the locations to back up exist.
	ErrNoLocations = errors.New("there is nothing to back up")
)
