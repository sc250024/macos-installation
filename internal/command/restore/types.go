package restore

import (
	"io"
	"os"
	"time"

	"github.com/sc250024/macos-installation/internal/prompt"
)

// Cipher abstracts recognizing and decrypting an encrypted backup file.
type Cipher interface {
	Decrypt(ciphertext []byte, password string) ([]byte, error)
	IsEncrypted(data []byte) bool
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
	ReadFile(path string) ([]byte, error)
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
	// Out receives progress messages. It defaults to standard output.
	Out      io.Writer
	Prompter prompt.Reader
}

type defaultEnvironment struct{}
