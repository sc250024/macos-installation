package prompt

import "errors"

var (
	// ErrNotATerminal indicates that a password is needed, but standard input is not a terminal to ask on.
	ErrNotATerminal = errors.New("cannot prompt for a password because standard input is not a terminal")
	// ErrPasswordMismatch indicates that the password and its confirmation differ.
	ErrPasswordMismatch = errors.New("the two entered passwords do not match")
)
