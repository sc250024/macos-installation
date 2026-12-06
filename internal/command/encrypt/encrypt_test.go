package encrypt

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sc250024/macos-installation/internal/constants"
	"github.com/sc250024/macos-installation/internal/encryption"
	"github.com/sc250024/macos-installation/internal/filesys"
)

const (
	testContents = "the contents of an unencrypted backup"
	testPassword = "open sesame"
)

// --- Fakes ---

// fakePrompter answers every prompt with the same password.
type fakePrompter struct {
	interactive bool
	password    string
}

func (f fakePrompter) IsInteractive() bool { return f.interactive }

func (f fakePrompter) ReadPassword(_ string) (string, error) {
	return f.password, nil
}

// --- Helpers ---

// newService returns a Service backed by the real filesystem and a cheap
// cipher, along with the buffer that captures its output.
func newService() (*Service, *bytes.Buffer) {
	out := &bytes.Buffer{}

	return &Service{
		Cipher:   encryption.Age{WorkFactor: 10},
		Files:    filesys.OS{},
		Out:      out,
		Prompter: fakePrompter{},
	}, out
}

// writeBackup stores contents as a backup file and returns its path.
func writeBackup(t *testing.T, contents []byte) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "backup.zip")
	if err := os.WriteFile(path, contents, 0o600); err != nil {
		t.Fatalf("write backup: %v", err)
	}

	return path
}

// --- Tests ---

func TestRun_WritesEncryptedCopy(t *testing.T) {
	backupFile := writeBackup(t, []byte(testContents))
	service, out := newService()

	err := service.Run(t.Context(), Options{BackupFile: backupFile, Password: testPassword})
	if err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	encryptedFile := backupFile + constants.EncryptedFileExtension

	if !strings.Contains(out.String(), "Encrypted file written to '"+encryptedFile+"'") {
		t.Errorf("output does not report the written file:\n%s", out.String())
	}

	ciphertext, err := os.ReadFile(encryptedFile)
	if err != nil {
		t.Fatalf("read encrypted file: %v", err)
	}

	plaintext, err := encryption.Age{}.Decrypt(ciphertext, testPassword)
	if err != nil {
		t.Fatalf("decrypt encrypted file: %v", err)
	}

	if string(plaintext) != testContents {
		t.Errorf("decrypted contents = %q, want %q", plaintext, testContents)
	}

	original, err := os.ReadFile(backupFile)
	if err != nil {
		t.Fatalf("read original file: %v", err)
	}

	if string(original) != testContents {
		t.Errorf("the original file was changed to %q", original)
	}
}

func TestRun_PromptsForPasswordOnTerminal(t *testing.T) {
	backupFile := writeBackup(t, []byte(testContents))

	service, _ := newService()
	service.Prompter = fakePrompter{interactive: true, password: testPassword}

	if err := service.Run(t.Context(), Options{BackupFile: backupFile}); err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	ciphertext, err := os.ReadFile(backupFile + constants.EncryptedFileExtension)
	if err != nil {
		t.Fatalf("read encrypted file: %v", err)
	}

	if _, err := (encryption.Age{}).Decrypt(ciphertext, testPassword); err != nil {
		t.Errorf("the file was not encrypted with the password that was typed: %v", err)
	}
}

func TestRun_Errors(t *testing.T) {
	alreadyEncrypted, err := encryption.Age{WorkFactor: 10}.Encrypt([]byte(testContents), testPassword)
	if err != nil {
		t.Fatalf("encrypt fixture: %v", err)
	}

	tests := []struct {
		name     string
		opts     Options
		prompter fakePrompter
		wantErr  error
	}{
		{
			name:    "no backup file",
			opts:    Options{Password: testPassword},
			wantErr: ErrBackupFileRequired,
		},
		{
			name:    "missing backup file",
			opts:    Options{BackupFile: filepath.Join(t.TempDir(), "missing.zip"), Password: testPassword},
			wantErr: os.ErrNotExist,
		},
		{
			name:    "already encrypted",
			opts:    Options{BackupFile: writeBackup(t, alreadyEncrypted), Password: testPassword},
			wantErr: ErrAlreadyEncrypted,
		},
		{
			name:    "no password and no terminal",
			opts:    Options{BackupFile: writeBackup(t, []byte(testContents))},
			wantErr: ErrPasswordRequired,
		},
		{
			name:     "empty answer on the terminal",
			opts:     Options{BackupFile: writeBackup(t, []byte(testContents))},
			prompter: fakePrompter{interactive: true},
			wantErr:  ErrPasswordRequired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, _ := newService()
			service.Prompter = tt.prompter

			if err := service.Run(t.Context(), tt.opts); !errors.Is(err, tt.wantErr) {
				t.Errorf("Run error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestRun_CancelledContext(t *testing.T) {
	service, _ := newService()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := service.Run(ctx, Options{BackupFile: writeBackup(t, []byte(testContents)), Password: testPassword})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Run error = %v, want %v", err, context.Canceled)
	}
}

func TestNewService_WiresEveryDependency(t *testing.T) {
	service := NewService()

	if service.Cipher == nil || service.Files == nil || service.Out == nil || service.Prompter == nil {
		t.Errorf("NewService left a dependency unset: %+v", service)
	}
}
