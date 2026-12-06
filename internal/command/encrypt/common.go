package encrypt

import (
	"fmt"

	"github.com/sc250024/macos-installation/internal/prompt"
)

// passwordLabel is shown when asking for the password to encrypt with.
const passwordLabel = "Password"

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
