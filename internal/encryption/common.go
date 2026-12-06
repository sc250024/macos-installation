// Package encryption protects backup archives with a password.
package encryption

import "bytes"

// ageHeader is the line every age file starts with.
const ageHeader = "age-encryption.org/v1\n"

// IsEncrypted reports whether data is an age encrypted file. The format starts
// with a fixed header, so this is an exact check rather than a guess.
func IsEncrypted(data []byte) bool {
	return bytes.HasPrefix(data, []byte(ageHeader))
}
