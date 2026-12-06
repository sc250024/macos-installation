// Package prompt asks the user for a password on the terminal.
package prompt

import "fmt"

// confirmationLabel is shown when a password has to be typed a second time.
const confirmationLabel = "Repeat for confirmation"

// Password asks for a password, showing label. With confirm set, it asks a
// second time and returns ErrPasswordMismatch when the two answers differ.
//
// An empty answer is returned as is, without asking for confirmation, so that
// the caller decides whether a password is optional.
func Password(reader Reader, label string, confirm bool) (string, error) {
	if !reader.IsInteractive() {
		return "", ErrNotATerminal
	}

	password, err := reader.ReadPassword(label + ": ")
	if err != nil {
		return "", fmt.Errorf("read password: %w", err)
	}

	if password == "" || !confirm {
		return password, nil
	}

	confirmation, err := reader.ReadPassword(confirmationLabel + ": ")
	if err != nil {
		return "", fmt.Errorf("read password confirmation: %w", err)
	}

	if confirmation != password {
		return "", ErrPasswordMismatch
	}

	return password, nil
}
