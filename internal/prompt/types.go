package prompt

// Reader reads a password from whoever is running the command.
type Reader interface {
	// IsInteractive reports whether there is someone to ask.
	IsInteractive() bool
	// ReadPassword shows label and returns what was typed, without echoing it.
	ReadPassword(label string) (string, error)
}

// Terminal is the Reader used in production. It reads from standard input, and
// writes labels to standard error so that they never end up in redirected
// output.
type Terminal struct{}
