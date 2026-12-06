package encryption

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"filippo.io/age"
)

// New returns an Age that encrypts with the default work factor.
func New() Age {
	return Age{}
}

// Decrypt returns the plaintext of ciphertext. It returns ErrIncorrectPassword
// when password is not the one the data was encrypted with.
func (Age) Decrypt(ciphertext []byte, password string) ([]byte, error) {
	if password == "" {
		return nil, ErrEmptyPassword
	}

	if !IsEncrypted(ciphertext) {
		return nil, ErrNotEncrypted
	}

	identity, err := age.NewScryptIdentity(password)
	if err != nil {
		return nil, fmt.Errorf("create decryption identity: %w", err)
	}

	reader, err := age.Decrypt(bytes.NewReader(ciphertext), identity)
	if errors.Is(err, age.ErrIncorrectIdentity) {
		return nil, ErrIncorrectPassword
	}

	if err != nil {
		return nil, fmt.Errorf("decrypt: %w", err)
	}

	plaintext, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("decrypt: %w", err)
	}

	return plaintext, nil
}

// Encrypt returns plaintext encrypted with password.
func (a Age) Encrypt(plaintext []byte, password string) ([]byte, error) {
	if password == "" {
		return nil, ErrEmptyPassword
	}

	if IsEncrypted(plaintext) {
		return nil, ErrAlreadyEncrypted
	}

	recipient, err := age.NewScryptRecipient(password)
	if err != nil {
		return nil, fmt.Errorf("create encryption recipient: %w", err)
	}

	if a.WorkFactor > 0 {
		recipient.SetWorkFactor(a.WorkFactor)
	}

	var ciphertext bytes.Buffer

	writer, err := age.Encrypt(&ciphertext, recipient)
	if err != nil {
		return nil, fmt.Errorf("encrypt: %w", err)
	}

	if _, err := writer.Write(plaintext); err != nil {
		return nil, fmt.Errorf("encrypt: %w", err)
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("encrypt: %w", err)
	}

	return ciphertext.Bytes(), nil
}

// IsEncrypted reports whether data is an age encrypted file.
func (Age) IsEncrypted(data []byte) bool {
	return IsEncrypted(data)
}
