// Package encrypt protects an existing, unencrypted backup file with a password.
package encrypt

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/sc250024/macos-installation/internal/color"
	"github.com/sc250024/macos-installation/internal/constants"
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

	plaintext, err := s.Files.ReadFile(backupFile)
	if err != nil {
		return fmt.Errorf("read backup: %w", err)
	}

	if s.Cipher.IsEncrypted(plaintext) {
		return fmt.Errorf("%w: %s", ErrAlreadyEncrypted, backupFile)
	}

	password, err := s.resolvePassword(opts.Password)
	if err != nil {
		return err
	}

	ciphertext, err := s.Cipher.Encrypt(plaintext, password)
	if err != nil {
		return fmt.Errorf("encrypt backup '%s': %w", filepath.Base(backupFile), err)
	}

	encryptedFile := backupFile + constants.EncryptedFileExtension

	if err := s.Files.WriteFile(encryptedFile, ciphertext, constants.BackupFilePerm); err != nil {
		return fmt.Errorf("write encrypted backup: %w", err)
	}

	color.FprintGreenf(s.writer(), "Encrypted file written to '%s'\n", encryptedFile)

	return nil
}
