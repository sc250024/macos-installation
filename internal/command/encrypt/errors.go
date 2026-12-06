package encrypt

import "errors"

var (
	// ErrAlreadyEncrypted indicates a backup file that is already encrypted.
	ErrAlreadyEncrypted = errors.New("backup file is already encrypted")
	// ErrBackupFileRequired indicates that no backup file path was given.
	ErrBackupFileRequired = errors.New("a backup file is required")
	// ErrPasswordRequired indicates that no password was given to encrypt with.
	ErrPasswordRequired = errors.New("a password must be specified to encrypt a backup file")
)
