package decrypt

import (
	"io"
	"os"

	"github.com/sc250024/macos-installation/internal/prompt"
)

// Cipher abstracts recognizing and decrypting an encrypted backup file.
type Cipher interface {
	Decrypt(ciphertext []byte, password string) ([]byte, error)
	IsEncrypted(data []byte) bool
}

// FileSystem abstracts reading the encrypted backup file and writing its decrypted copy.
type FileSystem interface {
	ReadFile(path string) ([]byte, error)
	WriteFile(path string, data []byte, perm os.FileMode) error
}

// Options holds the settings of one decrypt run.
type Options struct {
	// BackupFile is the path of the encrypted backup file.
	BackupFile string
	// Password decrypts the backup. When it is empty the user is asked for it,
	// provided there is a terminal to ask on.
	Password string
}

// Service holds the injectable dependencies for decrypt operations.
type Service struct {
	Cipher Cipher
	Files  FileSystem
	// Out receives progress messages. It defaults to standard output.
	Out      io.Writer
	Prompter prompt.Reader
}
