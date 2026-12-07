package encrypt

import (
	"fmt"
	"io"
	"os"

	"github.com/sc250024/macos-installation/internal/encryption"
	"github.com/sc250024/macos-installation/internal/prompt"
)

// passwordLabel is shown when asking for the password to encrypt with.
const passwordLabel = "Password"

// open opens the backup file for reading, and returns it along with its size
// in bytes. It refuses a file that is encrypted already.
func (s *Service) open(backupFile string) (*os.File, int64, error) {
	file, err := s.Files.Open(backupFile)
	if err != nil {
		return nil, 0, fmt.Errorf("read backup: %w", err)
	}

	size, err := s.inspect(file)
	if err != nil {
		_ = file.Close()

		return nil, 0, err
	}

	return file, size, nil
}

// inspect returns the size in bytes of the opened backup file. It refuses a
// file that is encrypted already.
func (s *Service) inspect(file *os.File) (int64, error) {
	header, err := encryption.ReadHeader(file)
	if err != nil {
		return 0, fmt.Errorf("read backup: %w", err)
	}

	if s.Cipher.IsEncrypted(header) {
		return 0, fmt.Errorf("%w: %s", ErrAlreadyEncrypted, file.Name())
	}

	info, err := file.Stat()
	if err != nil {
		return 0, fmt.Errorf("read backup: %w", err)
	}

	return info.Size(), nil
}

// resolvePassword returns the password to encrypt with. When none was given and
// there is a terminal, it asks for one twice, to catch a typing mistake that
// would make the file impossible to decrypt.
func (s *Service) resolvePassword(password string) (string, error) {
	if password != "" {
		return password, nil
	}

	if s.Prompter == nil || !s.Prompter.IsInteractive() {
		return "", ErrPasswordRequired
	}

	answer, err := prompt.Password(s.Prompter, passwordLabel, true)
	if err != nil {
		return "", fmt.Errorf("ask for a password: %w", err)
	}

	if answer == "" {
		return "", ErrPasswordRequired
	}

	return answer, nil
}

// encrypt copies plaintext to ciphertext, and finishes the encrypted data.
func encrypt(ciphertext io.WriteCloser, plaintext io.Reader) error {
	if _, err := io.Copy(ciphertext, plaintext); err != nil {
		return fmt.Errorf("copy: %w", err)
	}

	// Closing is what encrypts the last of the data.
	if err := ciphertext.Close(); err != nil {
		return fmt.Errorf("finish: %w", err)
	}

	return nil
}
