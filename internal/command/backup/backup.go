// Package backup archives the files and directories that make up a macOS development environment.
package backup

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

	data, err := s.buildArchive(ctx, locations, opts.ToolVersion)
	if err != nil {
		return err
	}

	return s.write(backupFile, data, password)
}

// buildArchive returns a ZIP archive holding every file beneath locations, and
// the manifest that describes them.
func (s *Service) buildArchive(ctx context.Context, locations []string, toolVersion string) ([]byte, error) {
	homeDir := s.Env.HomeDir()

	files, err := filesys.RecursiveFileList(locations)
	if err != nil {
		return nil, fmt.Errorf("list files to back up: %w", err)
	}

	builder := archive.NewBuilder()
	digests := make(map[string]string, len(files))

	for _, file := range files {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("backup interrupted: %w", err)
		}

		location, err := manifest.NewLocation(file, homeDir)
		if err != nil {
			return nil, fmt.Errorf("describe %s: %w", file, err)
		}

		digest, err := builder.AddFile(location.ArchivePath(), file)
		if err != nil {
			return nil, fmt.Errorf("archive %s: %w", file, err)
		}

		digests[location.ArchivePath()] = digest
	}

	document, err := s.newManifest(locations, digests, toolVersion)
	if err != nil {
		return nil, err
	}

	encoded, err := manifest.Marshal(document)
	if err != nil {
		return nil, fmt.Errorf("build manifest: %w", err)
	}

	if err := builder.AddBytes(constants.ManifestFileName, encoded); err != nil {
		return nil, fmt.Errorf("archive manifest: %w", err)
	}

	data, err := builder.Bytes()
	if err != nil {
		return nil, fmt.Errorf("finish backup: %w", err)
	}

	return data, nil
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

// write stores the archive at backupFile, encrypting it first when there is a password.
func (s *Service) write(backupFile string, data []byte, password string) error {
	if password == "" {
		color.FprintYellow(s.writer(), "No password was given, so the backup is not encrypted.")
	} else {
		encrypted, err := s.Cipher.Encrypt(data, password)
		if err != nil {
			return fmt.Errorf("encrypt backup: %w", err)
		}

		data = encrypted
		backupFile = encryptedPath(backupFile)
	}

	if err := s.Files.WriteFile(backupFile, data, constants.BackupFilePerm); err != nil {
		return fmt.Errorf("write backup: %w", err)
	}

	color.FprintGreenf(s.writer(), "Backup written to '%s'\n", backupFile)

	return nil
}
