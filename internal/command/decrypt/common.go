package decrypt

import (
	"fmt"
	"strings"

	"github.com/sc250024/macos-installation/internal/constants"
	"github.com/sc250024/macos-installation/internal/prompt"
)

// passwordLabel is shown when asking for the password of an encrypted backup.
const passwordLabel = "Password"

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
