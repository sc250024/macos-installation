package backup

import (
	"io"
	"os"
	"time"

	"github.com/sc250024/macos-installation/internal/prompt"
)

// Cipher abstracts encrypting a finished backup archive with a password.
type Cipher interface {
	Encrypt(plaintext []byte, password string) ([]byte, error)
}

// Environment abstracts what a backup records about where and when it was taken.
type Environment interface {
	HomeDir() string
	Hostname() string
	Now() time.Time
	User() string
}

// FileSystem abstracts the filesystem calls a backup makes outside of reading
// the files it archives.
type FileSystem interface {
	Stat(path string) (os.FileInfo, error)
	WriteFile(path string, data []byte, perm os.FileMode) error
}

// Options holds the settings of one backup run.
type Options struct {
	// BackupFile is the path of the backup file to write.
	BackupFile string
	// DryRun lists what would be backed up without writing anything.
	DryRun bool
	// ExtraLocations are backed up in addition to the default locations.
	ExtraLocations []string
	// Password encrypts the backup. When it is empty the user is asked for one,
	// provided there is a terminal to ask on.
	Password string
	// ToolVersion is recorded in the manifest.
	ToolVersion string
}

// Service holds the injectable dependencies for backup operations.
type Service struct {
	Cipher Cipher
	Env    Environment
	Files  FileSystem
	// Out receives progress messages. It defaults to standard output.
	Out      io.Writer
	Prompter prompt.Reader
}

type defaultEnvironment struct{}
