package encrypt

import (
	"io"
	"os"

	"github.com/sc250024/macos-installation/internal/prompt"
)

// Cipher abstracts recognizing and producing an encrypted backup file.
type Cipher interface {
	Encrypt(plaintext []byte, password string) ([]byte, error)
	IsEncrypted(data []byte) bool
}

// FileSystem abstracts reading the backup file and writing its encrypted copy.
type FileSystem interface {
	ReadFile(path string) ([]byte, error)
	WriteFile(path string, data []byte, perm os.FileMode) error
}

// Options holds the settings of one encrypt run.
type Options struct {
	// BackupFile is the path of the unencrypted backup file.
	BackupFile string
	// Password encrypts the backup. When it is empty the user is asked for one,
	// provided there is a terminal to ask on.
	Password string
}

// Service holds the injectable dependencies for encrypt operations.
type Service struct {
	Cipher Cipher
	Files  FileSystem
	// Out receives progress messages. It defaults to standard output.
	Out      io.Writer
	Prompter prompt.Reader
}
