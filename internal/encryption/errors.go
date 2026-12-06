package encryption

import "errors"

var (
	// ErrAlreadyEncrypted indicates an attempt to encrypt data that is already encrypted.
	ErrAlreadyEncrypted = errors.New("data is already encrypted")
	// ErrEmptyPassword indicates that no password was supplied.
	ErrEmptyPassword = errors.New("password must not be empty")
	// ErrIncorrectPassword indicates that the supplied password does not decrypt the data.
	ErrIncorrectPassword = errors.New("password was incorrect")
	// ErrNotEncrypted indicates an attempt to decrypt data that is not encrypted.
	ErrNotEncrypted = errors.New("data is not encrypted")
)
