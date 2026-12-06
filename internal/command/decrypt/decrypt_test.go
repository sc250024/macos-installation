package decrypt

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sc250024/macos-installation/internal/encryption"
	"github.com/sc250024/macos-installation/internal/filesys"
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

// encryptedBackup returns testContents encrypted with testPassword.
func encryptedBackup(t *testing.T) []byte {
	t.Helper()

	ciphertext, err := encryption.Age{WorkFactor: 10}.Encrypt([]byte(testContents), testPassword)
	if err != nil {
		t.Fatalf("encrypt fixture: %v", err)
	}

	return ciphertext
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

	if service.Cipher == nil || service.Files == nil || service.Out == nil || service.Prompter == nil {
		t.Errorf("NewService left a dependency unset: %+v", service)
	}
}
