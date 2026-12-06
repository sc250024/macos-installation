package locations

import (
	"io"
	"os"
)

// Environment abstracts the user whose backup locations are listed.
type Environment interface {
	HomeDir() string
	User() string
}

// FileSystem abstracts probing whether a backup location exists.
type FileSystem interface {
	Stat(path string) (os.FileInfo, error)
}

// Options holds the settings of one run.
type Options struct {
	// Format is the name of the table format to print. Empty selects the default.
	Format string
}

// Service holds the injectable dependencies for listing backup locations.
type Service struct {
	Env   Environment
	Files FileSystem
	// Out receives the table. It defaults to standard output.
	Out io.Writer
}

type defaultEnvironment struct{}
