package decrypt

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
	testContents = "the contents of a backup"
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

// cancellingCipher interrupts the run as soon as the password is accepted.
type cancellingCipher struct {
	Cipher

	cancel context.CancelFunc
}

func (c cancellingCipher) Decrypt(src io.Reader, password string) (io.Reader, error) {
	plaintext, err := c.Cipher.Decrypt(src, password)
	if err != nil {
		return nil, fmt.Errorf("decrypt: %w", err)
	}

	c.cancel()

	return plaintext, nil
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

// writeFile stores contents under name in a new directory and returns the path.
func writeFile(t *testing.T, name string, contents []byte) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, contents, 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}

	return path
}

// encrypted returns plaintext encrypted with testPassword.
func encrypted(t *testing.T, plaintext []byte) []byte {
	t.Helper()

	ciphertext := &bytes.Buffer{}

	writer, err := encryption.Age{WorkFactor: 10}.Encrypt(ciphertext, testPassword)
	if err != nil {
		t.Fatalf("encrypt fixture: %v", err)
	}

	if _, err := writer.Write(plaintext); err != nil {
		t.Fatalf("encrypt fixture: %v", err)
	}

	if err := writer.Close(); err != nil {
		t.Fatalf("encrypt fixture: %v", err)
	}

	return ciphertext.Bytes()
}

// encryptedBackup returns testContents encrypted with testPassword.
func encryptedBackup(t *testing.T) []byte {
	t.Helper()

	return encrypted(t, []byte(testContents))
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

// largeContents returns enough data to fill several of the chunks the cipher
// works in, and a part of one.
func largeContents() []byte {
	contents := bytes.Repeat([]byte("0123456789abcdef"), 20_000)

	return append(contents, "the end"...)
}

// --- Tests ---

func TestRun_WritesDecryptedCopy(t *testing.T) {
	backupFile := writeFile(t, "backup.zip.enc", encryptedBackup(t))
	service, out := newService()

	err := service.Run(t.Context(), Options{BackupFile: backupFile, Password: testPassword})
	if err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	decryptedFile := strings.TrimSuffix(backupFile, ".enc")

	if !strings.Contains(out.String(), "Decrypted file written to '"+decryptedFile+"'") {
		t.Errorf("output does not report the written file:\n%s", out.String())
	}

	plaintext, err := os.ReadFile(decryptedFile)
	if err != nil {
		t.Fatalf("read decrypted file: %v", err)
	}

	if string(plaintext) != testContents {
		t.Errorf("decrypted contents = %q, want %q", plaintext, testContents)
	}

	info, err := os.Stat(decryptedFile)
	if err != nil {
		t.Fatalf("stat decrypted file: %v", err)
	}

	if info.Mode().Perm() != constants.BackupFilePerm {
		t.Errorf("decrypted file mode = %o, want %o", info.Mode().Perm(), constants.BackupFilePerm)
	}

	want := []string{"backup.zip", "backup.zip.enc"}
	if names := entryNames(t, filepath.Dir(backupFile)); !slices.Equal(names, want) {
		t.Errorf("the backup directory holds %v, want %v", names, want)
	}
}

func TestRun_LargeBackup(t *testing.T) {
	contents := largeContents()
	backupFile := writeFile(t, "backup.zip.enc", encrypted(t, contents))
	service, _ := newService()

	err := service.Run(t.Context(), Options{BackupFile: backupFile, Password: testPassword})
	if err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	plaintext, err := os.ReadFile(strings.TrimSuffix(backupFile, ".enc"))
	if err != nil {
		t.Fatalf("read decrypted file: %v", err)
	}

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

			tt.opts.BackupFile = writeFile(t, "backup.zip.enc", encryptedBackup(t))
			tt.opts.Password = testPassword

			if err := service.Run(t.Context(), tt.opts); err != nil {
				t.Fatalf("Run returned an error: %v", err)
			}

			for _, label := range []string{progress.LabelDerivingKey, progress.LabelDecrypting} {
				if got := strings.Contains(drawn.String(), label); got != tt.want {
					t.Errorf("phase %q drawn = %t, want %t:\n%s", label, got, tt.want, drawn.String())
				}
			}

			if strings.Contains(drawn.String(), "failed") {
				t.Errorf("a phase of a successful run is drawn as failed:\n%s", drawn.String())
			}

			// The lines never end up among the messages.
			if strings.Contains(out.String(), progress.LabelDecrypting) {
				t.Errorf("the messages hold progress lines:\n%s", out.String())
			}
		})
	}
}

func TestRun_DamagedBackupLeavesNoFile(t *testing.T) {
	// The damage sits in the last chunk, so that it is only found after most
	// of the backup has been decrypted and written.
	ciphertext := encrypted(t, largeContents())
	ciphertext[len(ciphertext)-1] ^= 0xff

	drawn := &bytes.Buffer{}
	backupFile := writeFile(t, "backup.zip.enc", ciphertext)

	service, out := newService()
	service.Progress = progress.Config{Out: drawn, Force: true}

	err := service.Run(t.Context(), Options{BackupFile: backupFile, Password: testPassword})
	if err == nil {
		t.Fatal("Run returned no error for a damaged backup")
	}

	if !strings.Contains(err.Error(), "backup.zip.enc") {
		t.Errorf("error %q does not name the backup file", err)
	}

	if names := entryNames(t, filepath.Dir(backupFile)); !slices.Equal(names, []string{"backup.zip.enc"}) {
		t.Errorf("a damaged backup left %v, want only the backup", names)
	}

	if strings.Contains(out.String(), "Decrypted file written") {
		t.Errorf("output reports a file for a damaged backup:\n%s", out.String())
	}

	if !strings.Contains(drawn.String(), "failed") {
		t.Errorf("the phase that failed is not drawn as failed:\n%s", drawn.String())
	}
}

func TestRun_FailureKeepsAnEarlierDecryptedFile(t *testing.T) {
	const earlier = "an earlier decrypted backup"

	backupFile := writeFile(t, "backup.zip.enc", encryptedBackup(t))
	decryptedFile := strings.TrimSuffix(backupFile, ".enc")

	if err := os.WriteFile(decryptedFile, []byte(earlier), 0o600); err != nil {
		t.Fatalf("write earlier file: %v", err)
	}

	service, _ := newService()

	err := service.Run(t.Context(), Options{BackupFile: backupFile, Password: "not the password"})
	if !errors.Is(err, encryption.ErrIncorrectPassword) {
		t.Fatalf("Run error = %v, want %v", err, encryption.ErrIncorrectPassword)
	}

	contents, err := os.ReadFile(decryptedFile)
	if err != nil {
		t.Fatalf("read earlier file: %v", err)
	}

	if string(contents) != earlier {
		t.Errorf("the earlier file was changed to %q", contents)
	}
}

func TestRun_CancelledContext(t *testing.T) {
	service, _ := newService()
	backupFile := writeFile(t, "backup.zip.enc", encryptedBackup(t))

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := service.Run(ctx, Options{BackupFile: backupFile, Password: testPassword})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Run error = %v, want %v", err, context.Canceled)
	}
}

func TestRun_InterruptedWhileDecrypting(t *testing.T) {
	drawn := &bytes.Buffer{}
	backupFile := writeFile(t, "backup.zip.enc", encryptedBackup(t))

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	service, _ := newService()
	service.Progress = progress.Config{Out: drawn, Force: true}
	// The run is interrupted once the password has been accepted.
	service.Cipher = cancellingCipher{Cipher: service.Cipher, cancel: cancel}

	err := service.Run(ctx, Options{BackupFile: backupFile, Password: testPassword})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Run error = %v, want %v", err, context.Canceled)
	}

	// Neither a decrypted file nor the temporary file it was written to is left.
	if names := entryNames(t, filepath.Dir(backupFile)); !slices.Equal(names, []string{"backup.zip.enc"}) {
		t.Errorf("an interrupted run left %v, want only the backup", names)
	}

	if !strings.Contains(drawn.String(), "failed") {
		t.Errorf("the interrupted phase is not drawn as failed:\n%s", drawn.String())
	}
}

func TestRun_PromptsForPasswordOnTerminal(t *testing.T) {
	backupFile := writeFile(t, "backup.zip.enc", encryptedBackup(t))

	service, _ := newService()
	service.Prompter = fakePrompter{interactive: true, password: testPassword}

	if err := service.Run(t.Context(), Options{BackupFile: backupFile}); err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	if _, err := os.Stat(strings.TrimSuffix(backupFile, ".enc")); err != nil {
		t.Errorf("the decrypted file was not written: %v", err)
	}
}

func TestRun_Errors(t *testing.T) {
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
			opts:    Options{BackupFile: filepath.Join(t.TempDir(), "missing.zip.enc"), Password: testPassword},
			wantErr: os.ErrNotExist,
		},
		{
			name:    "not encrypted",
			opts:    Options{BackupFile: writeFile(t, "backup.zip", []byte(testContents)), Password: testPassword},
			wantErr: ErrNotEncrypted,
		},
		{
			name: "wrong password",
			opts: Options{
				BackupFile: writeFile(t, "backup.zip.enc", encryptedBackup(t)),
				Password:   "not the password",
			},
			wantErr: encryption.ErrIncorrectPassword,
		},
		{
			name:    "no password and no terminal",
			opts:    Options{BackupFile: writeFile(t, "backup.zip.enc", encryptedBackup(t))},
			wantErr: ErrPasswordRequired,
		},
		{
			name:     "empty answer on the terminal",
			opts:     Options{BackupFile: writeFile(t, "backup.zip.enc", encryptedBackup(t))},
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

func TestRun_WrongPasswordNamesTheFile(t *testing.T) {
	backupFile := writeFile(t, "backup.zip.enc", encryptedBackup(t))
	service, _ := newService()

	err := service.Run(t.Context(), Options{BackupFile: backupFile, Password: "not the password"})
	if err == nil {
		t.Fatal("Run returned no error for a wrong password")
	}

	for _, want := range []string{"backup.zip.enc", "was incorrect"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err, want)
		}
	}
}

func TestDecryptedPath(t *testing.T) {
	tests := []struct {
		name       string
		backupFile string
		want       string
	}{
		{name: "encrypted extension is removed", backupFile: "/tmp/backup.zip.enc", want: "/tmp/backup.zip"},
		{name: "other names never map onto themselves", backupFile: "/tmp/backup.age", want: "/tmp/backup.age.dec"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := decryptedPath(tt.backupFile); got != tt.want {
				t.Errorf("decryptedPath = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNewService_WiresEveryDependency(t *testing.T) {
	service := NewService()

	if service.Cipher == nil || service.Files == nil || service.Out == nil ||
		service.Progress.Out == nil || service.Prompter == nil {
		t.Errorf("NewService left a dependency unset: %+v", service)
	}
}
