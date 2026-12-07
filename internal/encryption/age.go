package encryption

import (
	"bufio"
	"errors"
	"fmt"
	"io"

	"filippo.io/age"
)

// New returns an Age that encrypts with the default work factor.
func New() Age {
	return Age{}
}

// Decrypt returns a reader of the plaintext of the encrypted data in src. It
// returns ErrIncorrectPassword when password is not the one the data was
// encrypted with.
//
// The plaintext is decrypted as it is read, and damage to the data only shows
// as an error from the read that reaches it. Whatever was read before that is
// then incomplete, and has to be thrown away.
func (Age) Decrypt(src io.Reader, password string) (io.Reader, error) {
	if password == "" {
		return nil, ErrEmptyPassword
	}

	// A failed Peek leaves the header short, which is not an age file either.
	buffered := bufio.NewReader(src)
	if header, _ := buffered.Peek(HeaderLength); !IsEncrypted(header) {
		return nil, ErrNotEncrypted
	}

	identity, err := age.NewScryptIdentity(password)
	if err != nil {
		return nil, fmt.Errorf("create decryption identity: %w", err)
	}

	plaintext, err := age.Decrypt(buffered, identity)
	if errors.Is(err, age.ErrIncorrectIdentity) {
		return nil, ErrIncorrectPassword
	}

	if err != nil {
		return nil, fmt.Errorf("decrypt: %w", err)
	}

	return plaintext, nil
}

// DecryptAt returns the plaintext of the size bytes of encrypted data in src,
// along with its length, for a caller that reads it out of order. It returns
// ErrIncorrectPassword when password is not the one the data was encrypted with.
//
// The plaintext is decrypted as it is read, and damage to the data only shows
// as an error from the read that reaches it.
func (Age) DecryptAt(src io.ReaderAt, size int64, password string) (io.ReaderAt, int64, error) {
	if password == "" {
		return nil, 0, ErrEmptyPassword
	}

	header, err := ReadHeader(src)
	if err != nil {
		return nil, 0, err
	}

	if !IsEncrypted(header) {
		return nil, 0, ErrNotEncrypted
	}

	identity, err := age.NewScryptIdentity(password)
	if err != nil {
		return nil, 0, fmt.Errorf("create decryption identity: %w", err)
	}

	plaintext, plaintextSize, err := age.DecryptReaderAt(src, size, identity)
	if errors.Is(err, age.ErrIncorrectIdentity) {
		return nil, 0, ErrIncorrectPassword
	}

	if err != nil {
		return nil, 0, fmt.Errorf("decrypt: %w", err)
	}

	return plaintext, plaintextSize, nil
}

// Encrypt returns a writer that encrypts what is written to it with password,
// and writes the result to dst. Closing the writer finishes the encrypted data.
// It does not close dst.
func (a Age) Encrypt(dst io.Writer, password string) (io.WriteCloser, error) {
	if password == "" {
		return nil, ErrEmptyPassword
	}

	recipient, err := age.NewScryptRecipient(password)
	if err != nil {
		return nil, fmt.Errorf("create encryption recipient: %w", err)
	}

	if a.WorkFactor > 0 {
		recipient.SetWorkFactor(a.WorkFactor)
	}

	writer, err := age.Encrypt(dst, recipient)
	if err != nil {
		return nil, fmt.Errorf("encrypt: %w", err)
	}

	return writer, nil
}

// IsEncrypted reports whether header starts an age encrypted file.
func (Age) IsEncrypted(header []byte) bool {
	return IsEncrypted(header)
}
