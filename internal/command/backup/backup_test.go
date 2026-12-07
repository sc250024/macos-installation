package backup

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sc250024/macos-installation/internal/archive"
	"github.com/sc250024/macos-installation/internal/constants"
	"github.com/sc250024/macos-installation/internal/encryption"
	"github.com/sc250024/macos-installation/internal/filesys"
	"github.com/sc250024/macos-installation/internal/manifest"
	"github.com/sc250024/macos-installation/internal/progress"
)

var errWrite = errors.New("disk full")

// --- Fakes ---

type fakeEnvironment struct {
	homeDir string
}

func (f fakeEnvironment) HomeDir() string  { return f.homeDir }
func (f fakeEnvironment) Hostname() string { return "test-host" }
func (f fakeEnvironment) User() string     { return "test-user" }

func (f fakeEnvironment) Now() time.Time {
	return time.Date(2026, time.December, 6, 20, 0, 0, 0, time.UTC)
}

// fakePrompter answers every prompt with the same password.
type fakePrompter struct {
	interactive bool
	password    string
	asked       int
}

func (f *fakePrompter) IsInteractive() bool { return f.interactive }

func (f *fakePrompter) ReadPassword(_ string) (string, error) {
	f.asked++

	return f.password, nil
}

// failingWriter is a filesystem on which nothing can be written.
type failingWriter struct {
	filesys.OS
}

func (failingWriter) WriteAtomic(_ string, _ os.FileMode, _ func(io.Writer) error) error {
	return errWrite
}

// --- Helpers ---

// newHome creates a home directory holding a few of the default backup locations.
func newHome(t *testing.T) string {
	t.Helper()

	homeDir := t.TempDir()

	files := map[string]string{
		".zshrc":             "export EDITOR=vim\n",
		".gitconfig":         "[user]\n\tname = Test User\n",
		".ssh/id_ed25519":    "private key",
		".ssh/config":        "Host *\n",
		".vim/colors/my.vim": "colorscheme\n",
	}

	for name, contents := range files {
		path := filepath.Join(homeDir, filepath.FromSlash(name))

		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("create parent of %s: %v", path, err)
		}

		if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
	}

	return homeDir
}

// newService returns a Service backed by the real filesystem, with everything
// else faked, along with the buffer that captures its output.
func newService(homeDir string) (*Service, *bytes.Buffer) {
	out := &bytes.Buffer{}

	return &Service{
		Cipher:   encryption.Age{WorkFactor: 10},
		Env:      fakeEnvironment{homeDir: homeDir},
		Files:    filesys.OS{},
		Out:      out,
		Prompter: &fakePrompter{},
	}, out
}

// readBackup opens the archive in data and returns it with its manifest.
func readBackup(t *testing.T, data []byte) (*archive.Reader, *manifest.Manifest) {
	t.Helper()

	reader, err := archive.Open(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("open backup: %v", err)
	}

	encoded, err := reader.ReadFile(constants.ManifestFileName)
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}

	document, err := manifest.Parse(encoded)
	if err != nil {
		t.Fatalf("parse manifest: %v", err)
	}

	return reader, document
}

// decryptBackup returns the archive inside the encrypted backup in data.
func decryptBackup(t *testing.T, data []byte, password string) []byte {
	t.Helper()

	reader, err := encryption.Age{}.Decrypt(bytes.NewReader(data), password)
	if err != nil {
		t.Fatalf("decrypt backup: %v", err)
	}

	decrypted, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("decrypt backup: %v", err)
	}

	return decrypted
}

// entryNames returns the names of everything in dir, hidden files included.
func entryNames(t *testing.T, dir string) []string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read directory %s: %v", dir, err)
	}

	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}

	return names
}

// mustReadFile returns the contents of the file at path.
func mustReadFile(t *testing.T, path string) []byte {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	return data
}

// --- Tests ---

func TestRun_DryRunWritesNothing(t *testing.T) {
	homeDir := newHome(t)
	backupFile := filepath.Join(t.TempDir(), "backup.zip")
	service, out := newService(homeDir)

	err := service.Run(t.Context(), Options{BackupFile: backupFile, DryRun: true})
	if err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	output := out.String()

	wantLines := []string{
		"[DRY-RUN] Creating backup file 'backup.zip' of the following locations:",
		"- " + filepath.Join(homeDir, ".ssh"),
		"- " + filepath.Join(homeDir, ".zshrc"),
	}
	for _, want := range wantLines {
		if !strings.Contains(output, want) {
			t.Errorf("output is missing %q:\n%s", want, output)
		}
	}

	if _, err := os.Stat(backupFile); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a dry run wrote the backup file: %v", err)
	}
}

func TestRun_WritesArchiveWithManifest(t *testing.T) {
	homeDir := newHome(t)
	backupFile := filepath.Join(t.TempDir(), "backup.zip")
	service, out := newService(homeDir)

	err := service.Run(t.Context(), Options{BackupFile: backupFile, ToolVersion: "1.2.3"})
	if err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	if !strings.Contains(out.String(), "Backup written to '"+backupFile+"'") {
		t.Errorf("output does not report the written file:\n%s", out.String())
	}

	reader, document := readBackup(t, mustReadFile(t, backupFile))

	wantNames := []string{
		"home/.gitconfig",
		"home/.ssh/config",
		"home/.ssh/id_ed25519",
		"home/.vim/colors/my.vim",
		"home/.zshrc",
		"manifest.json",
	}
	if got := reader.Names(); !slices.Equal(got, wantNames) {
		t.Errorf("archive holds %v, want %v", got, wantNames)
	}

	wantLocations := []manifest.Location{
		{Base: "home", Path: ".gitconfig"},
		{Base: "home", Path: ".ssh"},
		{Base: "home", Path: ".vim"},
		{Base: "home", Path: ".zshrc"},
	}
	if !slices.Equal(document.Locations, wantLocations) {
		t.Errorf("manifest locations = %v, want %v", document.Locations, wantLocations)
	}

	if document.User != "test-user" || document.Hostname != "test-host" || document.ToolVersion != "1.2.3" {
		t.Errorf("manifest metadata = %+v, want the values of the fake environment", document)
	}

	if document.HomeDir != homeDir {
		t.Errorf("manifest home directory = %q, want %q", document.HomeDir, homeDir)
	}

	wantDigest, err := filesys.FileSHA256(filepath.Join(homeDir, ".zshrc"))
	if err != nil {
		t.Fatalf("hash .zshrc: %v", err)
	}

	if got := document.Files["home/.zshrc"]; got != wantDigest {
		t.Errorf("manifest digest of .zshrc = %q, want %q", got, wantDigest)
	}

	if len(document.Files) != len(wantNames)-1 {
		t.Errorf("manifest lists %d files, want %d", len(document.Files), len(wantNames)-1)
	}
}

func TestRun_BackupFileIsPrivate(t *testing.T) {
	backupFile := filepath.Join(t.TempDir(), "backup.zip")
	service, _ := newService(newHome(t))

	if err := service.Run(t.Context(), Options{BackupFile: backupFile}); err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	info, err := os.Stat(backupFile)
	if err != nil {
		t.Fatalf("stat backup file: %v", err)
	}

	if info.Mode().Perm() != constants.BackupFilePerm {
		t.Errorf("backup file mode = %o, want %o", info.Mode().Perm(), constants.BackupFilePerm)
	}
}

func TestRun_PasswordEncryptsBackup(t *testing.T) {
	backupFile := filepath.Join(t.TempDir(), "backup.zip")
	service, _ := newService(newHome(t))

	err := service.Run(t.Context(), Options{BackupFile: backupFile, Password: "open sesame"})
	if err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	if _, err := os.Stat(backupFile); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("an unencrypted backup was written as well: %v", err)
	}

	encrypted := mustReadFile(t, backupFile+constants.EncryptedFileExtension)
	if !encryption.IsEncrypted(encrypted) {
		t.Fatal("the backup written with a password is not encrypted")
	}

	readBackup(t, decryptBackup(t, encrypted, "open sesame"))
}

func TestRun_ReportsProgress(t *testing.T) {
	tests := []struct {
		name string
		opts Options
		want []string
	}{
		{
			name: "unencrypted backup",
			opts: Options{},
			want: []string{progress.LabelScanning, progress.LabelArchiving},
		},
		{
			name: "encrypted backup",
			opts: Options{Password: "open sesame"},
			want: []string{progress.LabelScanning, progress.LabelDerivingKey, progress.LabelArchiving},
		},
		{name: "dry run", opts: Options{DryRun: true}},
		{name: "progress switched off", opts: Options{NoProgress: true}},
	}

	labels := []string{progress.LabelScanning, progress.LabelDerivingKey, progress.LabelArchiving}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			drawn := &bytes.Buffer{}

			service, out := newService(newHome(t))
			service.Progress = progress.Config{Out: drawn, Force: true}

			tt.opts.BackupFile = filepath.Join(t.TempDir(), "backup.zip")

			if err := service.Run(t.Context(), tt.opts); err != nil {
				t.Fatalf("Run returned an error: %v", err)
			}

			for _, label := range labels {
				if got, want := strings.Contains(drawn.String(), label), slices.Contains(tt.want, label); got != want {
					t.Errorf("phase %q drawn = %t, want %t:\n%s", label, got, want, drawn.String())
				}
			}

			if strings.Contains(drawn.String(), "failed") {
				t.Errorf("a phase of a successful backup is drawn as failed:\n%s", drawn.String())
			}

			// The lines never end up among the messages.
			if strings.Contains(out.String(), progress.LabelScanning) {
				t.Errorf("the messages hold progress lines:\n%s", out.String())
			}
		})
	}
}

func TestRun_PromptsForPasswordOnTerminal(t *testing.T) {
	tests := []struct {
		name          string
		answer        string
		wantAsked     int
		wantEncrypted bool
	}{
		{name: "answer encrypts the backup", answer: "open sesame", wantAsked: 2, wantEncrypted: true},
		{name: "empty answer leaves it unencrypted", answer: "", wantAsked: 1, wantEncrypted: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backupFile := filepath.Join(t.TempDir(), "backup.zip")
			prompter := &fakePrompter{interactive: true, password: tt.answer}

			service, _ := newService(newHome(t))
			service.Prompter = prompter

			if err := service.Run(t.Context(), Options{BackupFile: backupFile}); err != nil {
				t.Fatalf("Run returned an error: %v", err)
			}

			if prompter.asked != tt.wantAsked {
				t.Errorf("prompted %d times, want %d", prompter.asked, tt.wantAsked)
			}

			written := backupFile
			if tt.wantEncrypted {
				written += constants.EncryptedFileExtension
			}

			if got := encryption.IsEncrypted(mustReadFile(t, written)); got != tt.wantEncrypted {
				t.Errorf("backup encrypted = %t, want %t", got, tt.wantEncrypted)
			}
		})
	}
}

func TestRun_DryRunDoesNotPrompt(t *testing.T) {
	prompter := &fakePrompter{interactive: true, password: "open sesame"}

	service, _ := newService(newHome(t))
	service.Prompter = prompter

	err := service.Run(t.Context(), Options{BackupFile: filepath.Join(t.TempDir(), "backup.zip"), DryRun: true})
	if err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	if prompter.asked != 0 {
		t.Errorf("a dry run prompted for a password %d times", prompter.asked)
	}
}

func TestRun_ExtraLocationOutsideHome(t *testing.T) {
	homeDir := newHome(t)
	extraDir := filepath.Join(t.TempDir(), "extra")
	backupFile := filepath.Join(t.TempDir(), "backup.zip")

	if err := os.MkdirAll(extraDir, 0o755); err != nil {
		t.Fatalf("create extra location: %v", err)
	}

	if err := os.WriteFile(filepath.Join(extraDir, "settings.json"), []byte("{}"), 0o644); err != nil {
		t.Fatalf("write extra file: %v", err)
	}

	service, _ := newService(homeDir)

	err := service.Run(t.Context(), Options{BackupFile: backupFile, ExtraLocations: []string{extraDir}})
	if err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	_, document := readBackup(t, mustReadFile(t, backupFile))

	want := manifest.Location{
		Base: constants.ArchiveRootPrefix,
		Path: strings.TrimPrefix(filepath.ToSlash(extraDir), "/"),
	}
	if !slices.Contains(document.Locations, want) {
		t.Errorf("manifest locations %v do not contain %v", document.Locations, want)
	}

	if _, found := document.Files[want.ArchivePath()+"/settings.json"]; !found {
		t.Errorf("manifest files %v do not contain the extra file", document.Files)
	}
}

func TestRun_ExtraLocationInsideDefaultIsNotRepeated(t *testing.T) {
	homeDir := newHome(t)
	backupFile := filepath.Join(t.TempDir(), "backup.zip")
	service, _ := newService(homeDir)

	err := service.Run(t.Context(), Options{
		BackupFile:     backupFile,
		ExtraLocations: []string{filepath.Join(homeDir, ".ssh", "config"), filepath.Join(homeDir, ".zshrc")},
	})
	if err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	_, document := readBackup(t, mustReadFile(t, backupFile))

	wantLocations := []manifest.Location{
		{Base: "home", Path: ".gitconfig"},
		{Base: "home", Path: ".ssh"},
		{Base: "home", Path: ".vim"},
		{Base: "home", Path: ".zshrc"},
	}
	if !slices.Equal(document.Locations, wantLocations) {
		t.Errorf("manifest locations = %v, want %v", document.Locations, wantLocations)
	}
}

func TestRun_Errors(t *testing.T) {
	homeDir := newHome(t)
	backupFile := filepath.Join(t.TempDir(), "backup.zip")

	tests := []struct {
		name    string
		homeDir string
		opts    Options
		wantErr error
	}{
		{
			name:    "no backup file",
			homeDir: homeDir,
			opts:    Options{},
			wantErr: ErrBackupFileRequired,
		},
		{
			name:    "extra location that does not exist",
			homeDir: homeDir,
			opts:    Options{BackupFile: backupFile, ExtraLocations: []string{filepath.Join(homeDir, "missing")}},
			wantErr: ErrLocationNotFound,
		},
		{
			name:    "home directory as an extra location",
			homeDir: homeDir,
			opts:    Options{BackupFile: backupFile, ExtraLocations: []string{homeDir}},
			wantErr: manifest.ErrLocationIsHomeDir,
		},
		{
			name:    "nothing to back up",
			homeDir: t.TempDir(),
			opts:    Options{BackupFile: backupFile},
			wantErr: ErrNoLocations,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, _ := newService(tt.homeDir)

			if err := service.Run(t.Context(), tt.opts); !errors.Is(err, tt.wantErr) {
				t.Errorf("Run error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestRun_WriteFailure(t *testing.T) {
	service, _ := newService(newHome(t))
	service.Files = failingWriter{}

	err := service.Run(t.Context(), Options{BackupFile: filepath.Join(t.TempDir(), "backup.zip")})
	if !errors.Is(err, errWrite) {
		t.Errorf("Run error = %v, want %v", err, errWrite)
	}
}

func TestRun_CancelledContext(t *testing.T) {
	drawn := &bytes.Buffer{}
	backupDir := t.TempDir()

	service, _ := newService(newHome(t))
	service.Progress = progress.Config{Out: drawn, Force: true}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := service.Run(ctx, Options{BackupFile: filepath.Join(backupDir, "backup.zip"), Password: "open sesame"})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Run error = %v, want %v", err, context.Canceled)
	}

	// Neither a backup nor the temporary file it was being written to is left.
	if names := entryNames(t, backupDir); len(names) != 0 {
		t.Errorf("an interrupted backup left %v behind", names)
	}

	if !strings.Contains(drawn.String(), "failed") {
		t.Errorf("the interrupted phase is not drawn as failed:\n%s", drawn.String())
	}
}

func TestRun_ReplacesAnExistingBackup(t *testing.T) {
	backupDir := t.TempDir()
	backupFile := filepath.Join(backupDir, "backup.zip")

	// World-readable on purpose, so the test can tell that the mode is replaced too.
	if err := os.WriteFile(backupFile, []byte("an earlier backup"), 0o644); err != nil {
		t.Fatalf("write existing backup: %v", err)
	}

	service, _ := newService(newHome(t))

	if err := service.Run(t.Context(), Options{BackupFile: backupFile}); err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	readBackup(t, mustReadFile(t, backupFile))

	info, err := os.Stat(backupFile)
	if err != nil {
		t.Fatalf("stat backup file: %v", err)
	}

	if info.Mode().Perm() != constants.BackupFilePerm {
		t.Errorf("backup file mode = %o, want %o", info.Mode().Perm(), constants.BackupFilePerm)
	}

	if names := entryNames(t, backupDir); !slices.Equal(names, []string{"backup.zip"}) {
		t.Errorf("the backup directory holds %v, want only the backup", names)
	}
}

func TestRun_BackupFileInsideALocation(t *testing.T) {
	homeDir := newHome(t)
	extraDir := filepath.Join(t.TempDir(), "extra")

	if err := os.MkdirAll(extraDir, 0o755); err != nil {
		t.Fatalf("create extra location: %v", err)
	}

	if err := os.WriteFile(filepath.Join(extraDir, "settings.json"), []byte("{}"), 0o644); err != nil {
		t.Fatalf("write extra file: %v", err)
	}

	backupFile := filepath.Join(extraDir, "backup.zip")
	service, _ := newService(homeDir)

	err := service.Run(t.Context(), Options{BackupFile: backupFile, ExtraLocations: []string{extraDir}})
	if err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	// The backup is written into the location while that location is archived.
	reader, _ := readBackup(t, mustReadFile(t, backupFile))

	for _, name := range reader.Names() {
		if strings.Contains(name, "backup.zip") {
			t.Errorf("the backup holds %q, a copy of itself", name)
		}
	}
}

func TestRemoveNested(t *testing.T) {
	// "/a-b" sorts between "/a" and "/a/b", so the nested path does not directly
	// follow the location that contains it.
	locations := []string{"/a", "/a-b", "/a/b", "/c"}
	want := []string{"/a", "/a-b", "/c"}

	if got := removeNested(locations); !slices.Equal(got, want) {
		t.Errorf("removeNested = %v, want %v", got, want)
	}
}

func TestNewService_WiresEveryDependency(t *testing.T) {
	service := NewService()

	if service.Cipher == nil || service.Env == nil || service.Files == nil ||
		service.Out == nil || service.Progress.Out == nil || service.Prompter == nil {
		t.Errorf("NewService left a dependency unset: %+v", service)
	}

	if service.Env.HomeDir() == "" || service.Env.User() == "" || service.Env.Hostname() == "" {
		t.Error("the default environment returned an empty value")
	}

	if service.Env.Now().IsZero() {
		t.Error("the default environment returned a zero time")
	}
}
