// Package decrypt removes the password protection from an encrypted backup file.
package decrypt

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/sc250024/macos-installation/internal/color"
	"github.com/sc250024/macos-installation/internal/constants"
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

	ciphertext, err := s.Files.ReadFile(backupFile)
	if err != nil {
		return fmt.Errorf("read backup: %w", err)
	}

	if !s.Cipher.IsEncrypted(ciphertext) {
		return fmt.Errorf("%w: %s", ErrNotEncrypted, backupFile)
	}

	password, err := s.resolvePassword(opts.Password)
	if err != nil {
		return err
	}

	plaintext, err := s.Cipher.Decrypt(ciphertext, password)
	if err != nil {
		return fmt.Errorf("decrypt backup '%s': %w", filepath.Base(backupFile), err)
	}

	decryptedFile := decryptedPath(backupFile)

	if err := s.Files.WriteFile(decryptedFile, plaintext, constants.BackupFilePerm); err != nil {
		return fmt.Errorf("write decrypted backup: %w", err)
	}

	color.FprintGreenf(s.writer(), "Decrypted file written to '%s'\n", decryptedFile)

	return nil
}
