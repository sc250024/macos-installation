package prompt

import (
	"fmt"
	"os"

	"golang.org/x/term"
)

// IsInteractive reports whether standard input is a terminal.
func (Terminal) IsInteractive() bool {
	return term.IsTerminal(int(os.Stdin.Fd()))
}

// ReadPassword shows label and reads a line from the terminal without echoing it.
func (Terminal) ReadPassword(label string) (string, error) {
	_, _ = fmt.Fprint(os.Stderr, label)

	password, err := term.ReadPassword(int(os.Stdin.Fd()))

	// The terminal does not echo the newline that ended the input either.
	_, _ = fmt.Fprintln(os.Stderr)

	if err != nil {
		return "", fmt.Errorf("read from terminal: %w", err)
	}

	return string(password), nil
}
