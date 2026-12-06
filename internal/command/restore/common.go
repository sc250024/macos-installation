package restore

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/sc250024/macos-installation/internal/archive"
	"github.com/sc250024/macos-installation/internal/constants"
	"github.com/sc250024/macos-installation/internal/filesys"
	"github.com/sc250024/macos-installation/internal/manifest"
	"github.com/sc250024/macos-installation/internal/prompt"
)

const (
	// passwordLabel is shown when asking for the password of an encrypted backup.
	passwordLabel = "Password"
	// tempDirPattern names the directory a backup is extracted into before its
	// contents are moved into place.
	tempDirPattern = constants.ApplicationName + "-restore-*"
)

// executable returns the location of the program name on PATH, or fallback
// when it is not installed.
func (s *Service) executable(name, fallback string) string {
	path, err := s.Executables.LookPath(name)
	if err != nil {
		return fallback
	}

	return path
}

// exists reports whether path exists.
func (s *Service) exists(path string) (bool, error) {
	_, err := s.Files.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("check path: %w", err)
	}

	return true, nil
}

// replaceFile writes contents to path with the mode perm. Whatever is at path
// is removed first, so that a read-only file or a symbolic link the backup put
// there is replaced rather than written through.
func (s *Service) replaceFile(path, contents string, perm os.FileMode) error {
	if err := s.Files.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("replace file: %w", err)
	}

	if err := s.Files.WriteFile(path, []byte(contents), perm); err != nil {
		return fmt.Errorf("replace file: %w", err)
	}

	// The mode given to WriteFile is filtered by the umask, so it is set again.
	if err := s.Files.Chmod(path, perm); err != nil {
		return fmt.Errorf("replace file: %w", err)
	}

	return nil
}

// resolvePassword returns the password to decrypt with. When none was given and
// there is a terminal, it asks for one.
func (s *Service) resolvePassword(password string) (string, error) {
	if password != "" {
		return password, nil
	}

	if s.Prompter == nil || !s.Prompter.IsInteractive() {
		return "", ErrPasswordRequired
	}

	answer, err := prompt.Password(s.Prompter, passwordLabel, false)
	if err != nil {
		return "", fmt.Errorf("ask for the password: %w", err)
	}

	if answer == "" {
		return "", ErrPasswordRequired
	}

	return answer, nil
}

// extractAndVerify extracts the archive into tempDir, and checks every file
// against the digest the manifest recorded for it.
func extractAndVerify(reader *archive.Reader, document *manifest.Manifest, tempDir string) error {
	if err := reader.ExtractAll(tempDir); err != nil {
		return fmt.Errorf("extract backup: %w", err)
	}

	for name, want := range document.Files {
		if !fs.ValidPath(name) {
			return fmt.Errorf("%w: unsafe file name %q", ErrInvalidManifest, name)
		}

		got, err := filesys.FileSHA256(filepath.Join(tempDir, filepath.FromSlash(name)))
		if err != nil {
			return fmt.Errorf("verify %s: %w", name, err)
		}

		if got != want {
			return fmt.Errorf("%w: %s", ErrDigestMismatch, name)
		}
	}

	return nil
}
