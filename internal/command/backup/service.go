package backup

import (
	"io"
	"os"
	"time"

	"github.com/sc250024/macos-installation/internal/constants"
	"github.com/sc250024/macos-installation/internal/encryption"
	"github.com/sc250024/macos-installation/internal/filesys"
	"github.com/sc250024/macos-installation/internal/progress"
	"github.com/sc250024/macos-installation/internal/prompt"
)

// NewService returns a Service wired to production dependencies.
func NewService() *Service {
	return &Service{
		Cipher:   encryption.New(),
		Env:      defaultEnvironment{},
		Files:    filesys.OS{},
		Out:      os.Stdout,
		Progress: progress.Config{Out: os.Stderr},
		Prompter: prompt.Terminal{},
	}
}

// reporter returns what draws the progress lines of a run, which draws nothing
// when disabled is set.
func (s *Service) reporter(disabled bool) *progress.Reporter {
	cfg := s.Progress
	cfg.Disabled = cfg.Disabled || disabled

	return progress.New(cfg)
}

// writer resolves the message destination, so a Service built without an explicit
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

func (defaultEnvironment) Hostname() string {
	hostname, err := os.Hostname()
	if err != nil {
		return unknownHostname
	}

	return hostname
}

func (defaultEnvironment) Now() time.Time {
	return time.Now()
}

func (defaultEnvironment) User() string {
	return constants.CurrentUser
}
