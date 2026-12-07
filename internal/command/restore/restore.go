// Package restore puts the contents of a backup back into place on a new machine.
package restore

import (
	"context"
	"fmt"
	"io"
	"path/filepath"

	"github.com/sc250024/macos-installation/internal/archive"
	"github.com/sc250024/macos-installation/internal/color"
	"github.com/sc250024/macos-installation/internal/constants"
	"github.com/sc250024/macos-installation/internal/filesys"
	"github.com/sc250024/macos-installation/internal/interrupt"
	"github.com/sc250024/macos-installation/internal/manifest"
	"github.com/sc250024/macos-installation/internal/progress"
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

	backup, err := s.open(backupFile, opts.Password)
	if err != nil {
		return err
	}

	// The archive is read out of the file for as long as it is being extracted.
	defer func() { _ = backup.file.Close() }()

	// An interrupt is only caught from here on, where there are extracted files
	// to remove. Until now it ended the command on the spot, as it has to while
	// the password is being asked for.
	ctx, stop := interrupt.Context(ctx)
	defer stop()

	reporter := s.reporter(opts.NoProgress)
	defer reporter.Stop()

	reader, document, err := s.read(backup, reporter)
	if err != nil {
		return err
	}

	tempDir, err := s.Files.MkdirTemp("", tempDirPattern)
	if err != nil {
		return fmt.Errorf("prepare extraction: %w", err)
	}

	defer func() { _ = s.Files.RemoveAll(tempDir) }()

	if err := extractAndVerify(ctx, reader, document, tempDir, reporter); err != nil {
		return err
	}

	// The progress lines end here. Moving the files prints a line for each location.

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

// open opens the backup file for reading. When the file is encrypted, it also
// settles the password to decrypt it with.
func (s *Service) open(backupFile, password string) (source, error) {
	file, err := s.Files.Open(backupFile)
	if err != nil {
		return source{}, fmt.Errorf("read backup: %w", err)
	}

	backup, err := s.inspect(file, password)
	if err != nil {
		_ = file.Close()

		return source{}, err
	}

	return backup, nil
}

// read returns the archive in the backup file, which it decrypts as the archive
// is read when the file is encrypted, together with the manifest of the archive.
func (s *Service) read(backup source, reporter *progress.Reporter) (*archive.Reader, *manifest.Manifest, error) {
	var contents io.ReaderAt = backup.file

	name := filepath.Base(backup.file.Name())
	size := backup.size

	if backup.password != "" {
		phase := reporter.Start(progress.LabelDerivingKey, 0)

		plaintext, plaintextSize, err := s.Cipher.DecryptAt(backup.file, backup.size, backup.password)
		if err != nil {
			return nil, nil, fmt.Errorf("decrypt backup '%s': %w", name, err)
		}

		phase.Done()

		contents, size = plaintext, plaintextSize
	}

	reader, err := archive.Open(contents, size)
	if err != nil {
		return nil, nil, fmt.Errorf("open backup '%s': %w", name, err)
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
