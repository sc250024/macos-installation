package encrypt

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/sc250024/macos-installation/internal/constants"
	"github.com/sc250024/macos-installation/internal/encryption"
	"github.com/sc250024/macos-installation/internal/filesys"
	"github.com/sc250024/macos-installation/internal/progress"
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

// cancellingCipher interrupts the run as soon as it starts to encrypt.
type cancellingCipher struct {
	Cipher

	cancel context.CancelFunc
}

func (c cancellingCipher) Encrypt(dst io.Writer, password string) (io.WriteCloser, error) {
	c.cancel()

	writer, err := c.Cipher.Encrypt(dst, password)
	if err != nil {
		return nil, fmt.Errorf("encrypt: %w", err)
	}

	return writer, nil
}

// --- Helpers ---

// decryptFile returns the contents of the encrypted file at path.
func decryptFile(t *testing.T, path, password string) []byte {
	t.Helper()

	file, err := os.Open(path)
	if err != nil {
		t.Fatalf("open encrypted file: %v", err)
	}

	defer func() { _ = file.Close() }()

	reader, err := encryption.Age{}.Decrypt(file, password)
	if err != nil {
		t.Fatalf("decrypt encrypted file: %v", err)
	}

	plaintext, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("decrypt encrypted file: %v", err)
	}

	return plaintext
}

// encryptedContents returns the test contents, encrypted with the test password.
func encryptedContents(t *testing.T) []byte {
	t.Helper()

	ciphertext := &bytes.Buffer{}

	writer, err := encryption.Age{WorkFactor: 10}.Encrypt(ciphertext, testPassword)
	if err != nil {
		t.Fatalf("encrypt fixture: %v", err)
	}

	if _, err := writer.Write([]byte(testContents)); err != nil {
		t.Fatalf("encrypt fixture: %v", err)
	}

	if err := writer.Close(); err != nil {
		t.Fatalf("encrypt fixture: %v", err)
	}

	return ciphertext.Bytes()
}

// entryNames returns the names of everything in dir, hidden files included.
func entryNames(t *testing.T, dir string) []string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read directory %s: %v", dir, err)
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}

	return names
}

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

	if plaintext := decryptFile(t, encryptedFile, testPassword); string(plaintext) != testContents {
		t.Errorf("decrypted contents = %q, want %q", plaintext, testContents)
	}

	original, err := os.ReadFile(backupFile)
	if err != nil {
		t.Fatalf("read original file: %v", err)
	}

	if string(original) != testContents {
		t.Errorf("the original file was changed to %q", original)
	}

	info, err := os.Stat(encryptedFile)
	if err != nil {
		t.Fatalf("stat encrypted file: %v", err)
	}

	if info.Mode().Perm() != constants.BackupFilePerm {
		t.Errorf("encrypted file mode = %o, want %o", info.Mode().Perm(), constants.BackupFilePerm)
	}

	want := []string{"backup.zip", "backup.zip" + constants.EncryptedFileExtension}
	if names := entryNames(t, filepath.Dir(backupFile)); !slices.Equal(names, want) {
		t.Errorf("the backup directory holds %v, want %v", names, want)
	}
}

func TestRun_LargeBackup(t *testing.T) {
	// Several of the chunks the cipher works in, and a part of one.
	contents := bytes.Repeat([]byte("0123456789abcdef"), 20_000)
	contents = append(contents, "the end"...)

	backupFile := writeBackup(t, contents)
	service, _ := newService()

	err := service.Run(t.Context(), Options{BackupFile: backupFile, Password: testPassword})
	if err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	plaintext := decryptFile(t, backupFile+constants.EncryptedFileExtension, testPassword)
	if !bytes.Equal(plaintext, contents) {
		t.Errorf("decrypting gave %d bytes that differ from the %d that were encrypted", len(plaintext), len(contents))
	}
}

func TestRun_ReportsProgress(t *testing.T) {
	tests := []struct {
		name string
		opts Options
		want bool
	}{
		{name: "progress drawn", opts: Options{}, want: true},
		{name: "progress switched off", opts: Options{NoProgress: true}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			drawn := &bytes.Buffer{}

			service, out := newService()
			service.Progress = progress.Config{Out: drawn, Force: true}

			tt.opts.BackupFile = writeBackup(t, []byte(testContents))
			tt.opts.Password = testPassword

			if err := service.Run(t.Context(), tt.opts); err != nil {
				t.Fatalf("Run returned an error: %v", err)
			}

			for _, label := range []string{progress.LabelDerivingKey, progress.LabelEncrypting} {
				if got := strings.Contains(drawn.String(), label); got != tt.want {
					t.Errorf("phase %q drawn = %t, want %t:\n%s", label, got, tt.want, drawn.String())
				}
			}

			if strings.Contains(drawn.String(), "failed") {
				t.Errorf("a phase of a successful run is drawn as failed:\n%s", drawn.String())
			}

			// The lines never end up among the messages.
			if strings.Contains(out.String(), progress.LabelEncrypting) {
				t.Errorf("the messages hold progress lines:\n%s", out.String())
			}
		})
	}
}

func TestRun_PromptsForPasswordOnTerminal(t *testing.T) {
	backupFile := writeBackup(t, []byte(testContents))

	service, _ := newService()
	service.Prompter = fakePrompter{interactive: true, password: testPassword}

	if err := service.Run(t.Context(), Options{BackupFile: backupFile}); err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	// Reading the file back fails the test unless the typed password opens it.
	plaintext := decryptFile(t, backupFile+constants.EncryptedFileExtension, testPassword)
	if string(plaintext) != testContents {
		t.Errorf("decrypted contents = %q, want %q", plaintext, testContents)
	}
}

func TestRun_Errors(t *testing.T) {
	alreadyEncrypted := encryptedContents(t)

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

			if tt.opts.BackupFile == "" {
				return
			}

			// A run that fails writes no file, and leaves no temporary one behind.
			for _, name := range entryNames(t, filepath.Dir(tt.opts.BackupFile)) {
				if name != filepath.Base(tt.opts.BackupFile) {
					t.Errorf("a failed run left %q behind", name)
				}
			}
		})
	}
}

func TestRun_CancelledContext(t *testing.T) {
	service, _ := newService()
	backupFile := writeBackup(t, []byte(testContents))

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := service.Run(ctx, Options{BackupFile: backupFile, Password: testPassword})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Run error = %v, want %v", err, context.Canceled)
	}
}

func TestRun_InterruptedWhileEncrypting(t *testing.T) {
	drawn := &bytes.Buffer{}
	backupFile := writeBackup(t, []byte(testContents))

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	service, _ := newService()
	service.Progress = progress.Config{Out: drawn, Force: true}
	// The run is interrupted once the encrypted file has been started.
	service.Cipher = cancellingCipher{Cipher: service.Cipher, cancel: cancel}

	err := service.Run(ctx, Options{BackupFile: backupFile, Password: testPassword})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Run error = %v, want %v", err, context.Canceled)
	}

	// Neither an encrypted file nor the temporary file it was written to is left.
	if names := entryNames(t, filepath.Dir(backupFile)); !slices.Equal(names, []string{"backup.zip"}) {
		t.Errorf("an interrupted run left %v, want only the backup", names)
	}

	if !strings.Contains(drawn.String(), "failed") {
		t.Errorf("the interrupted phase is not drawn as failed:\n%s", drawn.String())
	}
}

func TestNewService_WiresEveryDependency(t *testing.T) {
	service := NewService()

	if service.Cipher == nil || service.Files == nil || service.Out == nil ||
		service.Progress.Out == nil || service.Prompter == nil {
		t.Errorf("NewService left a dependency unset: %+v", service)
	}
}
