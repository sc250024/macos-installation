package encryption

// Age encrypts and decrypts data with a password, using the age file format and
// its scrypt passphrase recipient. What it writes can also be decrypted with the
// age command line tool.
type Age struct {
	// WorkFactor is the base-2 logarithm of the scrypt work factor used to
	// encrypt. Zero selects the default chosen by the age library. Tests lower
	// it, because the default deliberately takes about a second.
	WorkFactor int
}
