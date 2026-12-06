package decrypt

import "errors"

var (
	// ErrBackupFileRequired indicates that no backup file path was given.
	ErrBackupFileRequired = errors.New("a backup file is required")
	// ErrNotEncrypted indicates a backup file that is not encrypted.
	ErrNotEncrypted = errors.New("backup file is not encrypted")
	// ErrPasswordRequired indicates that no password was given to decrypt with.
	ErrPasswordRequired = errors.New("a password must be specified for an encrypted backup file")
)
