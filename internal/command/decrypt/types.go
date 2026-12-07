package decrypt

import (
	"io"
	"os"

	"github.com/sc250024/macos-installation/internal/progress"
	"github.com/sc250024/macos-installation/internal/prompt"
)

// Cipher abstracts recognizing and decrypting an encrypted backup file.
type Cipher interface {
	Decrypt(src io.Reader, password string) (io.Reader, error)
	IsEncrypted(header []byte) bool
}

// FileSystem abstracts reading the encrypted backup file and writing its decrypted copy.
type FileSystem interface {
	Open(path string) (*os.File, error)
	WriteAtomic(path string, perm os.FileMode, write func(io.Writer) error) error
}

// Options holds the settings of one decrypt run.
type Options struct {
	// BackupFile is the path of the encrypted backup file.
	BackupFile string
	// NoProgress turns the progress lines off.
	NoProgress bool
	// Password decrypts the backup. When it is empty the user is asked for it,
	// provided there is a terminal to ask on.
	Password string
}

// Service holds the injectable dependencies for decrypt operations.
type Service struct {
	Cipher Cipher
	Files  FileSystem
	// Out receives the messages of a run. It defaults to standard output.
	Out io.Writer
	// Progress says where the progress lines of a run are drawn. Without an
	// output, none are.
	Progress progress.Config
	Prompter prompt.Reader
}
