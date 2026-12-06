package restore

import "errors"

var (
	// ErrBackupFileRequired indicates that no backup file path was given.
	ErrBackupFileRequired = errors.New("a backup file is required")
	// ErrDigestMismatch indicates an extracted file whose contents differ from what the manifest recorded.
	ErrDigestMismatch = errors.New("extracted file does not match its recorded digest")
	// ErrInvalidManifest indicates a manifest that names a file outside the archive.
	ErrInvalidManifest = errors.New("invalid manifest")
	// ErrPasswordRequired indicates an encrypted backup for which no password was given.
	ErrPasswordRequired = errors.New("a password must be specified for an encrypted backup file")
)
