package restore

import (
	"io"
	"os"
	"time"

	"github.com/sc250024/macos-installation/internal/progress"
	"github.com/sc250024/macos-installation/internal/prompt"
)

// Cipher abstracts recognizing and decrypting an encrypted backup file.
type Cipher interface {
	DecryptAt(src io.ReaderAt, size int64, password string) (io.ReaderAt, int64, error)
	IsEncrypted(header []byte) bool
}

// Environment abstracts the machine and user a backup is restored for.
type Environment interface {
	HomeDir() string
	Now() time.Time
	OperatingSystem() string
	User() string
}

// Executables abstracts finding the programs the Git configuration refers to.
type Executables interface {
	LookPath(name string) (string, error)
}

// FileSystem abstracts the filesystem calls a restore makes outside of
// extracting and moving the backed up files.
type FileSystem interface {
	Chmod(path string, perm os.FileMode) error
	MkdirAll(path string, perm os.FileMode) error
	MkdirTemp(dir, pattern string) (string, error)
	Open(path string) (*os.File, error)
	Remove(path string) error
	RemoveAll(path string) error
	Stat(path string) (os.FileInfo, error)
	WriteFile(path string, data []byte, perm os.FileMode) error
}

// Options holds the settings of one restore run.
type Options struct {
	// BackupFile is the path of the backup file to restore from.
	BackupFile string
	// DryRun lists what would be restored without changing anything.
	DryRun bool
	// NoProgress turns the progress lines off.
	NoProgress bool
	// Password decrypts an encrypted backup. When it is empty and the backup is
	// encrypted the user is asked for it, provided there is a terminal to ask on.
	Password string
}

// Service holds the injectable dependencies for restore operations.
type Service struct {
	Cipher      Cipher
	Env         Environment
	Executables Executables
	Files       FileSystem
	// Out receives the messages of a run. It defaults to standard output.
	Out io.Writer
	// Progress says where the progress lines of a run are drawn. Without an
	// output, none are.
	Progress progress.Config
	Prompter prompt.Reader
}

type defaultEnvironment struct{}

// source is a backup file that was opened to restore from.
type source struct {
	file *os.File
	// password decrypts the file. It is empty for a file that is not encrypted.
	password string
	// size is the length of the file in bytes.
	size int64
}
