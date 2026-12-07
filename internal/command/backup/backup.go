// Package backup archives the files and directories that make up a macOS development environment.
package backup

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

// Run backs up the default locations and any extra ones into a single file. With
// a password the file is encrypted, and its name gains the encrypted extension.
func (s *Service) Run(ctx context.Context, opts Options) error {
	if opts.BackupFile == "" {
		return ErrBackupFileRequired
	}

	backupFile, err := filepath.Abs(opts.BackupFile)
	if err != nil {
		return fmt.Errorf("resolve backup file %s: %w", opts.BackupFile, err)
	}

	locations, err := s.collectLocations(opts.ExtraLocations)
	if err != nil {
		return err
	}

	message := describe(backupFile, locations)

	if opts.DryRun {
		color.FprintYellow(s.writer(), constants.DryRunPrefix+message)

		return nil
	}

	color.FprintGreen(s.writer(), message)

	// The password is asked for before the archive is built, so that nobody has
	// to wait for a large backup only to mistype it.
	password, err := s.resolvePassword(opts.Password)
	if err != nil {
		return err
	}

	if password == "" {
		color.FprintYellow(s.writer(), "No password was given, so the backup is not encrypted.")
	} else {
		backupFile = encryptedPath(backupFile)
	}

	// An interrupt is only caught from here on, where there is a partly written
	// file to remove. Until now it ended the command on the spot, as it has to
	// while the password is being asked for.
	ctx, stop := interrupt.Context(ctx)
	defer stop()

	reporter := s.reporter(opts.NoProgress)
	defer reporter.Stop()

	// The files are listed before the backup file is created, so that a backup
	// written into one of its own locations does not archive itself.
	backup, err := scan(locations, reporter)
	if err != nil {
		return err
	}

	backup.password = password
	backup.toolVersion = opts.ToolVersion

	err = s.Files.WriteAtomic(backupFile, constants.BackupFilePerm, func(dst io.Writer) error {
		return s.write(ctx, dst, backup, reporter)
	})
	if err != nil {
		return fmt.Errorf("write backup: %w", err)
	}

	color.FprintGreenf(s.writer(), "Backup written to '%s'\n", backupFile)

	return nil
}

// addFiles archives files, reading each of them through wrap, and returns
// their digests by archive path.
func (s *Service) addFiles(
	builder *archive.Builder, files []string, wrap archive.WrapFunc,
) (map[string]string, error) {
	homeDir := s.Env.HomeDir()
	digests := make(map[string]string, len(files))

	for _, file := range files {
		location, err := manifest.NewLocation(file, homeDir)
		if err != nil {
			return nil, fmt.Errorf("describe %s: %w", file, err)
		}

		// The error names the file already.
		digest, err := builder.AddFile(location.ArchivePath(), file, wrap)
		if err != nil {
			return nil, fmt.Errorf("add file: %w", err)
		}

		digests[location.ArchivePath()] = digest
	}

	return digests, nil
}

// newManifest describes a backup of locations, whose files have the given digests.
func (s *Service) newManifest(
	locations []string, digests map[string]string, toolVersion string,
) (*manifest.Manifest, error) {
	homeDir := s.Env.HomeDir()
	described := make([]manifest.Location, 0, len(locations))

	for _, location := range locations {
		entry, err := manifest.NewLocation(location, homeDir)
		if err != nil {
			return nil, fmt.Errorf("describe %s: %w", location, err)
		}

		described = append(described, entry)
	}

	return &manifest.Manifest{
		SchemaVersion: constants.ManifestSchemaVersion,
		CreatedAt:     s.Env.Now().UTC(),
		Hostname:      s.Env.Hostname(),
		ToolVersion:   toolVersion,
		User:          s.Env.User(),
		HomeDir:       homeDir,
		Locations:     described,
		Files:         digests,
	}, nil
}

// write sends the backup to dst, encrypting it first when there is a password.
func (s *Service) write(ctx context.Context, dst io.Writer, backup contents, reporter *progress.Reporter) error {
	if backup.password == "" {
		return s.writeArchive(ctx, dst, backup, reporter)
	}

	phase := reporter.Start(progress.LabelDerivingKey, 0)

	encrypted, err := s.Cipher.Encrypt(dst, backup.password)
	if err != nil {
		return fmt.Errorf("encrypt backup: %w", err)
	}

	phase.Done()

	if err := s.writeArchive(ctx, encrypted, backup, reporter); err != nil {
		return err
	}

	// Closing is what encrypts the last of the archive.
	if err := encrypted.Close(); err != nil {
		return fmt.Errorf("encrypt backup: %w", err)
	}

	return nil
}

// writeArchive sends dst a ZIP archive holding the files of the backup, and
// the manifest that describes them. It stops when ctx is cancelled.
func (s *Service) writeArchive(
	ctx context.Context, dst io.Writer, backup contents, reporter *progress.Reporter,
) error {
	phase := reporter.Start(progress.LabelArchiving, backup.size)
	builder := archive.NewBuilder(dst)

	digests, err := s.addFiles(builder, backup.files, func(source io.Reader) io.Reader {
		return phase.Reader(ctx, source)
	})
	if err != nil {
		return err
	}

	document, err := s.newManifest(backup.locations, digests, backup.toolVersion)
	if err != nil {
		return err
	}

	encoded, err := manifest.Marshal(document)
	if err != nil {
		return fmt.Errorf("build manifest: %w", err)
	}

	if err := builder.AddBytes(constants.ManifestFileName, encoded); err != nil {
		return fmt.Errorf("archive manifest: %w", err)
	}

	if err := builder.Close(); err != nil {
		return fmt.Errorf("finish backup: %w", err)
	}

	phase.Done()

	return nil
}

// scan lists the files beneath locations, and adds up their sizes.
func scan(locations []string, reporter *progress.Reporter) (contents, error) {
	phase := reporter.Start(progress.LabelScanning, 0)

	files, err := filesys.RecursiveFileList(locations)
	if err != nil {
		return contents{}, fmt.Errorf("list files to back up: %w", err)
	}

	size, err := filesys.TotalSize(files)
	if err != nil {
		return contents{}, fmt.Errorf("measure files to back up: %w", err)
	}

	phase.Done()

	return contents{files: files, locations: locations, size: size}, nil
}
