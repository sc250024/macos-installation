package backup

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/sc250024/macos-installation/internal/constants"
	"github.com/sc250024/macos-installation/internal/manifest"
	"github.com/sc250024/macos-installation/internal/prompt"
)

const (
	// passwordLabel is shown when asking for the password to encrypt a backup with.
	passwordLabel = "Password (leave empty for an unencrypted backup)"
	// unknownHostname is recorded when the machine's name cannot be determined.
	unknownHostname = "unknown"
)

// collectLocations returns the absolute paths to back up: the default locations
// that exist, followed by the extra ones, sorted and without duplicates.
func (s *Service) collectLocations(extra []string) ([]string, error) {
	homeDir := s.Env.HomeDir()

	locations, err := s.existingDefaults(homeDir)
	if err != nil {
		return nil, err
	}

	extras, err := s.resolveExtras(extra, homeDir)
	if err != nil {
		return nil, err
	}

	locations = append(locations, extras...)
	if len(locations) == 0 {
		return nil, ErrNoLocations
	}

	slices.Sort(locations)

	return removeNested(slices.Compact(locations)), nil
}

// existingDefaults returns the default backup locations that exist. A default
// location that is missing is not an error: few machines have all of them.
func (s *Service) existingDefaults(homeDir string) ([]string, error) {
	var locations []string

	for _, location := range constants.DefaultBackupLocations(homeDir) {
		found, err := s.exists(location)
		if err != nil {
			return nil, err
		}

		if found {
			locations = append(locations, location)
		}
	}

	return locations, nil
}

// exists reports whether path exists.
func (s *Service) exists(path string) (bool, error) {
	_, err := s.Files.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("check location: %w", err)
	}

	return true, nil
}

// resolveExtras returns the extra locations as absolute paths. Unlike a default
// location, an extra one was asked for by name, so it has to exist.
func (s *Service) resolveExtras(extra []string, homeDir string) ([]string, error) {
	locations := make([]string, 0, len(extra))

	for _, location := range extra {
		absolute, err := filepath.Abs(location)
		if err != nil {
			return nil, fmt.Errorf("resolve extra location %s: %w", location, err)
		}

		found, err := s.exists(absolute)
		if err != nil {
			return nil, err
		}

		if !found {
			return nil, fmt.Errorf("%w: %s", ErrLocationNotFound, location)
		}

		if _, err := manifest.NewLocation(absolute, homeDir); err != nil {
			return nil, fmt.Errorf("extra location: %w", err)
		}

		locations = append(locations, absolute)
	}

	return locations, nil
}

// resolvePassword returns the password to encrypt with. When none was given and
// there is a terminal, it asks for one; an empty answer means no encryption.
func (s *Service) resolvePassword(password string) (string, error) {
	if password != "" || s.Prompter == nil || !s.Prompter.IsInteractive() {
		return password, nil
	}

	answer, err := prompt.Password(s.Prompter, passwordLabel, true)
	if err != nil {
		return "", fmt.Errorf("ask for a password: %w", err)
	}

	return answer, nil
}

// describe returns the message that announces a backup and lists its locations.
func describe(backupFile string, locations []string) string {
	var message strings.Builder

	fmt.Fprintf(&message, "Creating backup file '%s' of the following locations:", filepath.Base(backupFile))

	for _, location := range locations {
		fmt.Fprintf(&message, "\n- %s", location)
	}

	return message.String()
}

// encryptedPath returns the name an encrypted copy of backupFile is written under.
func encryptedPath(backupFile string) string {
	if strings.HasSuffix(backupFile, constants.EncryptedFileExtension) {
		return backupFile
	}

	return backupFile + constants.EncryptedFileExtension
}

// removeNested drops every location that lies inside another one. The outer
// location already covers it, and restoring both would move the same files
// twice.
func removeNested(locations []string) []string {
	kept := make([]string, 0, len(locations))

	for _, location := range locations {
		nested := slices.ContainsFunc(locations, func(other string) bool {
			return strings.HasPrefix(location, other+string(filepath.Separator))
		})

		if !nested {
			kept = append(kept, location)
		}
	}

	return kept
}
