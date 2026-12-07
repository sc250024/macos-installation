// Package encrypt protects an existing, unencrypted backup file with a password.
package encrypt

import (
	"context"
	"fmt"
	"io"
	"path/filepath"

	"github.com/sc250024/macos-installation/internal/color"
	"github.com/sc250024/macos-installation/internal/constants"
	"github.com/sc250024/macos-installation/internal/interrupt"
	"github.com/sc250024/macos-installation/internal/progress"
)

// Run writes an encrypted copy of the backup file next to it, under the same
// name with the encrypted extension added. The original is left in place.
func (s *Service) Run(ctx context.Context, opts Options) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("encrypt interrupted: %w", err)
	}

	if opts.BackupFile == "" {
		return ErrBackupFileRequired
	}

	backupFile, err := filepath.Abs(opts.BackupFile)
	if err != nil {
		return fmt.Errorf("resolve backup file %s: %w", opts.BackupFile, err)
	}

	plaintext, size, err := s.open(backupFile)
	if err != nil {
		return err
	}

	defer func() { _ = plaintext.Close() }()

	password, err := s.resolvePassword(opts.Password)
	if err != nil {
		return err
	}

	// An interrupt is only caught from here on, where there is a partly written
	// file to remove. Until now it ended the command on the spot, as it has to
	// while the password is being asked for.
	ctx, stop := interrupt.Context(ctx)
	defer stop()

	reporter := s.reporter(opts.NoProgress)
	defer reporter.Stop()

	encryptedFile := backupFile + constants.EncryptedFileExtension

	err = s.Files.WriteAtomic(encryptedFile, constants.BackupFilePerm, func(dst io.Writer) error {
		phase := reporter.Start(progress.LabelDerivingKey, 0)

		ciphertext, err := s.Cipher.Encrypt(dst, password)
		if err != nil {
			return fmt.Errorf("encrypt backup '%s': %w", filepath.Base(backupFile), err)
		}

		phase.Done()

		phase = reporter.Start(progress.LabelEncrypting, size)

		if err := encrypt(ciphertext, phase.Reader(ctx, plaintext)); err != nil {
			return fmt.Errorf("encrypt backup '%s': %w", filepath.Base(backupFile), err)
		}

		phase.Done()

		return nil
	})
	if err != nil {
		return fmt.Errorf("write encrypted backup: %w", err)
	}

	color.FprintGreenf(s.writer(), "Encrypted file written to '%s'\n", encryptedFile)

	return nil
}
