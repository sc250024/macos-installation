package backup

import (
	"io"
	"os"
	"time"

	"github.com/sc250024/macos-installation/internal/progress"
	"github.com/sc250024/macos-installation/internal/prompt"
)

// Cipher abstracts encrypting a backup archive with a password while it is written.
type Cipher interface {
	Encrypt(dst io.Writer, password string) (io.WriteCloser, error)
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
	WriteAtomic(path string, perm os.FileMode, write func(io.Writer) error) error
}

// Options holds the settings of one backup run.
type Options struct {
	// BackupFile is the path of the backup file to write.
	BackupFile string
	// DryRun lists what would be backed up without writing anything.
	DryRun bool
	// ExtraLocations are backed up in addition to the default locations.
	ExtraLocations []string
	// NoProgress turns the progress lines off.
	NoProgress bool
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
	// Out receives the messages of a run. It defaults to standard output.
	Out io.Writer
	// Progress says where the progress lines of a run are drawn. Without an
	// output, none are.
	Progress progress.Config
	Prompter prompt.Reader
}

// contents describes what goes into one backup file.
type contents struct {
	// files are the paths of the files to archive.
	files []string
	// locations are the backed up locations, which the manifest lists.
	locations []string
	// password encrypts the backup, unless it is empty.
	password string
	// size is the combined size of files, in bytes.
	size int64
	// toolVersion is recorded in the manifest.
	toolVersion string
}

type defaultEnvironment struct{}
