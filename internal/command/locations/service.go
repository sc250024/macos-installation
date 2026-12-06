package locations

import (
	"io"
	"os"

	"github.com/sc250024/macos-installation/internal/constants"
	"github.com/sc250024/macos-installation/internal/filesys"
)

// NewService returns a Service wired to production dependencies.
func NewService() *Service {
	return &Service{
		Env:   defaultEnvironment{},
		Files: filesys.OS{},
		Out:   os.Stdout,
	}
}

// writer resolves the table destination, so a Service built without an explicit
// Out still writes to standard output instead of panicking on a nil writer.
func (s *Service) writer() io.Writer {
	if s.Out == nil {
		return os.Stdout
	}

	return s.Out
}

// --- Default implementations ---

func (defaultEnvironment) HomeDir() string {
	return constants.UserHomeDir
}

func (defaultEnvironment) User() string {
	return constants.CurrentUser
}
