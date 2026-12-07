package decrypt

import (
	"fmt"
	"os"
	"strings"

	"github.com/sc250024/macos-installation/internal/constants"
	"github.com/sc250024/macos-installation/internal/encryption"
	"github.com/sc250024/macos-installation/internal/prompt"
)

// passwordLabel is shown when asking for the password of an encrypted backup.
const passwordLabel = "Password"

// open opens the encrypted backup file for reading, and returns it along with
// its size in bytes. It refuses a file that is not encrypted.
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
// file that is not encrypted.
func (s *Service) inspect(file *os.File) (int64, error) {
	header, err := encryption.ReadHeader(file)
	if err != nil {
		return 0, fmt.Errorf("read backup: %w", err)
	}

	if !s.Cipher.IsEncrypted(header) {
		return 0, fmt.Errorf("%w: %s", ErrNotEncrypted, file.Name())
	}

	info, err := file.Stat()
	if err != nil {
		return 0, fmt.Errorf("read backup: %w", err)
	}

	return info.Size(), nil
}

// resolvePassword returns the password to decrypt with. When none was given and
// there is a terminal, it asks for one.
func (s *Service) resolvePassword(password string) (string, error) {
	if password != "" {
		return password, nil
	}

	if s.Prompter == nil || !s.Prompter.IsInteractive() {
		return "", ErrPasswordRequired
	}

	answer, err := prompt.Password(s.Prompter, passwordLabel, false)
	if err != nil {
		return "", fmt.Errorf("ask for the password: %w", err)
	}

	if answer == "" {
		return "", ErrPasswordRequired
	}

	return answer, nil
}

// decryptedPath returns the name the decrypted copy of backupFile is written
// under: the same name without the encrypted extension. A file that was never
// given that extension gets the decrypted one instead, so that the output can
// never overwrite the input.
func decryptedPath(backupFile string) string {
	if trimmed, found := strings.CutSuffix(backupFile, constants.EncryptedFileExtension); found {
		return trimmed
	}

	return backupFile + constants.DecryptedFileExtension
}
