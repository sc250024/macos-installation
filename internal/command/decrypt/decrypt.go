// Package decrypt removes the password protection from an encrypted backup file.
package decrypt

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

// Run writes a decrypted copy of the backup file next to it, under the same
// name without the encrypted extension. The original is left in place.
func (s *Service) Run(ctx context.Context, opts Options) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("decrypt interrupted: %w", err)
	}

	if opts.BackupFile == "" {
		return ErrBackupFileRequired
	}

	backupFile, err := filepath.Abs(opts.BackupFile)
	if err != nil {
		return fmt.Errorf("resolve backup file %s: %w", opts.BackupFile, err)
	}

	ciphertext, size, err := s.open(backupFile)
	if err != nil {
		return err
	}

	defer func() { _ = ciphertext.Close() }()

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

	// The password is checked before the decrypted file is created, so that a
	// wrong one never touches the disk.
	phase := reporter.Start(progress.LabelDerivingKey, 0)

	plaintext, err := s.Cipher.Decrypt(ciphertext, password)
	if err != nil {
		return fmt.Errorf("decrypt backup '%s': %w", filepath.Base(backupFile), err)
	}

	phase.Done()

	decryptedFile := decryptedPath(backupFile)

	err = s.Files.WriteAtomic(decryptedFile, constants.BackupFilePerm, func(dst io.Writer) error {
		// The decrypted data is a little smaller than the file it comes from,
		// which finishing the phase makes up for.
		phase := reporter.Start(progress.LabelDecrypting, size)

		if _, err := io.Copy(dst, phase.Reader(ctx, plaintext)); err != nil {
			return fmt.Errorf("decrypt backup '%s': %w", filepath.Base(backupFile), err)
		}

		phase.Done()

		return nil
	})
	if err != nil {
		return fmt.Errorf("write decrypted backup: %w", err)
	}

	color.FprintGreenf(s.writer(), "Decrypted file written to '%s'\n", decryptedFile)

	return nil
}
