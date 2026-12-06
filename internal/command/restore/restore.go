// Package restore puts the contents of a backup back into place on a new machine.
package restore

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/sc250024/macos-installation/internal/archive"
	"github.com/sc250024/macos-installation/internal/color"
	"github.com/sc250024/macos-installation/internal/constants"
	"github.com/sc250024/macos-installation/internal/filesys"
	"github.com/sc250024/macos-installation/internal/manifest"
)

// Run restores the backup file. It verifies every file against the manifest,
// moves each backed up location into place, and then writes the Git and SSH
// configuration for the current user.
func (s *Service) Run(ctx context.Context, opts Options) error {
	if opts.BackupFile == "" {
		return ErrBackupFileRequired
	}

	backupFile, err := filepath.Abs(opts.BackupFile)
	if err != nil {
		return fmt.Errorf("resolve backup file %s: %w", opts.BackupFile, err)
	}

	reader, document, err := s.open(backupFile, opts.Password)
	if err != nil {
		return err
	}

	tempDir, err := s.Files.MkdirTemp("", tempDirPattern)
	if err != nil {
		return fmt.Errorf("prepare extraction: %w", err)
	}

	defer func() { _ = s.Files.RemoveAll(tempDir) }()

	if err := extractAndVerify(reader, document, tempDir); err != nil {
		return err
	}

	if err := s.restoreLocations(ctx, document, tempDir, opts.DryRun); err != nil {
		return err
	}

	if err := s.configureGit(opts.DryRun); err != nil {
		return err
	}

	return s.configureSSH(opts.DryRun)
}

// moveAside copies whatever is at target to a dated sibling and then removes
// it, so that a restore never destroys what was already there.
func (s *Service) moveAside(target string) error {
	found, err := s.exists(target)
	if err != nil {
		return err
	}

	if !found {
		return nil
	}

	backupPath, err := filesys.CreateBackupCopy(target, s.Env.Now().Format(constants.BackupSuffixTimeFormat))
	if err != nil {
		return fmt.Errorf("back up existing path: %w", err)
	}

	color.FprintYellowf(s.writer(), "Path '%s' exists. Creating backup to '%s'.\n", target, backupPath)

	if err := s.Files.RemoveAll(target); err != nil {
		return fmt.Errorf("clear existing path: %w", err)
	}

	return nil
}

// open reads the backup file, decrypts it when it is encrypted, and returns the
// archive together with its manifest.
func (s *Service) open(backupFile, password string) (*archive.Reader, *manifest.Manifest, error) {
	data, err := s.Files.ReadFile(backupFile)
	if err != nil {
		return nil, nil, fmt.Errorf("read backup: %w", err)
	}

	if s.Cipher.IsEncrypted(data) {
		password, err = s.resolvePassword(password)
		if err != nil {
			return nil, nil, err
		}

		data, err = s.Cipher.Decrypt(data, password)
		if err != nil {
			return nil, nil, fmt.Errorf("decrypt backup '%s': %w", filepath.Base(backupFile), err)
		}
	}

	reader, err := archive.Open(data)
	if err != nil {
		return nil, nil, fmt.Errorf("open backup '%s': %w", filepath.Base(backupFile), err)
	}

	encoded, err := reader.ReadFile(constants.ManifestFileName)
	if err != nil {
		return nil, nil, fmt.Errorf("read manifest: %w", err)
	}

	document, err := manifest.Parse(encoded)
	if err != nil {
		return nil, nil, fmt.Errorf("read manifest: %w", err)
	}

	return reader, document, nil
}

// restoreLocation moves one extracted location from source to target.
func (s *Service) restoreLocation(source, target string, dryRun bool) error {
	found, err := s.exists(source)
	if err != nil {
		return err
	}

	// A directory that held no files when it was backed up leaves nothing to move.
	if !found {
		color.FprintYellowf(s.writer(), "Skipping '%s': the backup holds no files for it.\n", target)

		return nil
	}

	message := fmt.Sprintf("Moving '%s' to '%s'", source, target)

	if dryRun {
		color.FprintYellow(s.writer(), constants.DryRunPrefix+message)

		return nil
	}

	color.FprintGreen(s.writer(), message)

	if err := s.moveAside(target); err != nil {
		return err
	}

	if err := s.Files.MkdirAll(filepath.Dir(target), constants.DirPerm); err != nil {
		return fmt.Errorf("prepare restore location: %w", err)
	}

	if err := filesys.MovePath(source, target); err != nil {
		return fmt.Errorf("restore location: %w", err)
	}

	return nil
}

// restoreLocations moves every location the manifest lists into place.
func (s *Service) restoreLocations(
	ctx context.Context, document *manifest.Manifest, tempDir string, dryRun bool,
) error {
	homeDir := s.Env.HomeDir()

	for _, location := range document.Locations {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("restore interrupted: %w", err)
		}

		source := filepath.Join(tempDir, filepath.FromSlash(location.ArchivePath()))

		if err := s.restoreLocation(source, location.RestorePath(homeDir), dryRun); err != nil {
			return err
		}
	}

	return nil
}
