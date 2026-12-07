package restore

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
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

const testPassword = "open sesame"

var errLookPath = errors.New("executable not found")

// --- Fakes ---

type fakeEnvironment struct {
	homeDir         string
	operatingSystem string
}

func (f fakeEnvironment) HomeDir() string         { return f.homeDir }
func (f fakeEnvironment) OperatingSystem() string { return f.operatingSystem }
func (f fakeEnvironment) User() string            { return "new-user" }

func (f fakeEnvironment) Now() time.Time {
	return time.Date(2026, time.December, 6, 20, 0, 0, 0, time.UTC)
}

// fakeExecutables finds only the programs it was told about.
type fakeExecutables struct {
	paths map[string]string
}

func (f fakeExecutables) LookPath(name string) (string, error) {
	path, found := f.paths[name]
	if !found {
		return "", errLookPath
	}

	return path, nil
}

// fakePrompter answers every prompt with the same password.
type fakePrompter struct {
	interactive bool
	password    string
}

func (f fakePrompter) IsInteractive() bool { return f.interactive }

func (f fakePrompter) ReadPassword(_ string) (string, error) {
	return f.password, nil
}

// interruptingFiles interrupts the run as soon as the directory to extract into
// exists, and remembers where that directory is.
type interruptingFiles struct {
	FileSystem

	cancel  context.CancelFunc
	tempDir string
}

func (f *interruptingFiles) MkdirTemp(dir, pattern string) (string, error) {
	path, err := f.FileSystem.MkdirTemp(dir, pattern)
	if err != nil {
		return "", fmt.Errorf("create directory to extract into: %w", err)
	}

	f.tempDir = path
	f.cancel()

	return path, nil
}

// --- Helpers ---

// defaultFiles is the content of the backup most tests restore, keyed by archive path.
func defaultFiles() map[string]string {
	return map[string]string{
		"home/.zshrc":              "export EDITOR=vim\n",
		"home/.gitconfig":          "[user]\n\tname = Old Machine\n",
		"home/.ssh/id_ed25519":     "private key",
		"home/.ssh/id_ed25519.pub": "public key",
		"home/.ssh/known_hosts":    "github.com ssh-ed25519 AAAA\n",
	}
}

// defaultLocations lists the locations that defaultFiles belong to.
func defaultLocations() []manifest.Location {
	return []manifest.Location{
		{Base: constants.ArchiveHomePrefix, Path: ".gitconfig"},
		{Base: constants.ArchiveHomePrefix, Path: ".ssh"},
		{Base: constants.ArchiveHomePrefix, Path: ".zshrc"},
	}
}

// buildBackup returns a backup archive holding files, described by a manifest
// that lists locations.
func buildBackup(t *testing.T, files map[string]string, locations []manifest.Location) []byte {
	t.Helper()

	sourceDir := t.TempDir()
	data := &bytes.Buffer{}
	builder := archive.NewBuilder(data)
	digests := make(map[string]string, len(files))

	for name, contents := range files {
		source := filepath.Join(sourceDir, strings.ReplaceAll(name, "/", "_"))

		// World-readable on purpose, so the tests can tell that restore tightens key modes.
		if err := os.WriteFile(source, []byte(contents), 0o644); err != nil {
			t.Fatalf("write %s: %v", source, err)
		}

		digest, err := builder.AddFile(name, source, nil)
		if err != nil {
			t.Fatalf("archive %s: %v", name, err)
		}

		digests[name] = digest
	}

	encoded, err := manifest.Marshal(&manifest.Manifest{
		SchemaVersion: constants.ManifestSchemaVersion,
		CreatedAt:     time.Date(2026, time.November, 1, 12, 0, 0, 0, time.UTC),
		Hostname:      "old-machine",
		ToolVersion:   "1.0.0",
		User:          "old-user",
		HomeDir:       "/Users/old-user",
		Locations:     locations,
		Files:         digests,
	})
	if err != nil {
		t.Fatalf("encode manifest: %v", err)
	}

	if err := builder.AddBytes(constants.ManifestFileName, encoded); err != nil {
		t.Fatalf("archive manifest: %v", err)
	}

	if err := builder.Close(); err != nil {
		t.Fatalf("finish archive: %v", err)
	}

	return data.Bytes()
}

// encryptBackup returns data encrypted with testPassword.
func encryptBackup(t *testing.T, data []byte) []byte {
	t.Helper()

	encrypted := &bytes.Buffer{}

	writer, err := encryption.Age{WorkFactor: 10}.Encrypt(encrypted, testPassword)
	if err != nil {
		t.Fatalf("encrypt backup: %v", err)
	}

	if _, err := writer.Write(data); err != nil {
		t.Fatalf("encrypt backup: %v", err)
	}

	if err := writer.Close(); err != nil {
		t.Fatalf("encrypt backup: %v", err)
	}

	return encrypted.Bytes()
}

// writeBackup stores data as a backup file and returns its path.
func writeBackup(t *testing.T, data []byte) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "backup.zip")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write backup: %v", err)
	}

	return path
}

// newService returns a Service that restores into homeDir on the real
// filesystem, with everything else faked, along with the buffer that captures
// its output.
func newService(homeDir string) (*Service, *bytes.Buffer) {
	out := &bytes.Buffer{}

	return &Service{
		Cipher:      encryption.Age{WorkFactor: 10},
		Env:         fakeEnvironment{homeDir: homeDir, operatingSystem: constants.OSDarwin},
		Executables: fakeExecutables{paths: map[string]string{"gpg": "/test/bin/gpg"}},
		Files:       filesys.OS{},
		Out:         out,
		Prompter:    fakePrompter{},
	}, out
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

// mustReadFile returns the contents of the file at path.
func mustReadFile(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	return string(data)
}

// mustMode returns the permission bits of the file at path.
func mustMode(t *testing.T, path string) os.FileMode {
	t.Helper()

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}

	return info.Mode().Perm()
}

// --- Tests ---

func TestRun_RestoresFilesIntoHome(t *testing.T) {
	homeDir := t.TempDir()
	backupFile := writeBackup(t, buildBackup(t, defaultFiles(), defaultLocations()))
	service, out := newService(homeDir)

	if err := service.Run(t.Context(), Options{BackupFile: backupFile}); err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	if got := mustReadFile(t, filepath.Join(homeDir, ".zshrc")); got != "export EDITOR=vim\n" {
		t.Errorf(".zshrc = %q, want the backed up contents", got)
	}

	if got := mustReadFile(t, filepath.Join(homeDir, ".ssh", "known_hosts")); got != "github.com ssh-ed25519 AAAA\n" {
		t.Errorf(".ssh/known_hosts = %q, want the backed up contents", got)
	}

	for _, location := range []string{".gitconfig", ".ssh", ".zshrc"} {
		want := " to '" + filepath.Join(homeDir, location) + "'"
		if !strings.Contains(out.String(), want) {
			t.Errorf("output does not mention moving %s:\n%s", location, out.String())
		}
	}
}

func TestRun_WritesGitConfiguration(t *testing.T) {
	homeDir := t.TempDir()
	backupFile := writeBackup(t, buildBackup(t, defaultFiles(), defaultLocations()))
	service, _ := newService(homeDir)

	if err := service.Run(t.Context(), Options{BackupFile: backupFile}); err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	gitConfig := mustReadFile(t, filepath.Join(homeDir, ".gitconfig"))

	wantLines := []string{
		"\texcludesfile = " + homeDir + "/.gitignore_global",
		// gpg is on the fake PATH, sops is not and falls back.
		"\tprogram = /test/bin/gpg",
		"\ttextconv = " + constants.FallbackSopsPath + " -d",
	}
	for _, want := range wantLines {
		if !strings.Contains(gitConfig, want) {
			t.Errorf(".gitconfig is missing %q", want)
		}
	}

	if strings.Contains(gitConfig, "Old Machine") {
		t.Error(".gitconfig still holds the backed up contents instead of the rendered template")
	}

	if got := mustMode(t, filepath.Join(homeDir, ".gitconfig")); got != constants.GitConfigPerm {
		t.Errorf(".gitconfig mode = %o, want %o", got, constants.GitConfigPerm)
	}
}

func TestRun_WritesSSHConfiguration(t *testing.T) {
	tests := []struct {
		name            string
		operatingSystem string
		wantKeychain    bool
	}{
		{name: "macOS uses the keychain", operatingSystem: "darwin", wantKeychain: true},
		{name: "Linux does not", operatingSystem: "linux", wantKeychain: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			homeDir := t.TempDir()
			backupFile := writeBackup(t, buildBackup(t, defaultFiles(), defaultLocations()))

			service, _ := newService(homeDir)
			service.Env = fakeEnvironment{homeDir: homeDir, operatingSystem: tt.operatingSystem}

			if err := service.Run(t.Context(), Options{BackupFile: backupFile}); err != nil {
				t.Fatalf("Run returned an error: %v", err)
			}

			sshDir := filepath.Join(homeDir, ".ssh")
			sshConfig := mustReadFile(t, filepath.Join(sshDir, "config"))

			if !strings.Contains(sshConfig, "    User new-user\n") {
				t.Errorf(".ssh/config does not name the current user:\n%s", sshConfig)
			}

			if got := strings.Contains(sshConfig, "UseKeychain yes"); got != tt.wantKeychain {
				t.Errorf(".ssh/config has UseKeychain = %t, want %t", got, tt.wantKeychain)
			}

			wantModes := map[string]os.FileMode{
				sshDir:                                  constants.SSHDirPerm,
				filepath.Join(sshDir, "config"):         constants.SSHConfigPerm,
				filepath.Join(sshDir, "id_ed25519"):     constants.SSHKeyPerm,
				filepath.Join(sshDir, "id_ed25519.pub"): constants.SSHKeyPerm,
				filepath.Join(sshDir, "known_hosts"):    0o644,
			}
			for path, want := range wantModes {
				if got := mustMode(t, path); got != want {
					t.Errorf("mode of %s = %o, want %o", path, got, want)
				}
			}
		})
	}
}

func TestRun_DryRunChangesNothing(t *testing.T) {
	homeDir := t.TempDir()
	backupFile := writeBackup(t, buildBackup(t, defaultFiles(), defaultLocations()))
	service, out := newService(homeDir)

	if err := service.Run(t.Context(), Options{BackupFile: backupFile, DryRun: true}); err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	entries, err := os.ReadDir(homeDir)
	if err != nil {
		t.Fatalf("read home directory: %v", err)
	}

	if len(entries) != 0 {
		t.Errorf("a dry run created %d entries in the home directory", len(entries))
	}

	wantLines := []string{
		"[DRY-RUN] Moving '",
		" to '" + filepath.Join(homeDir, ".zshrc") + "'",
		"[DRY-RUN] Writing Git configuration to '" + filepath.Join(homeDir, ".gitconfig") + "'",
		"[DRY-RUN] Writing SSH configuration to '" + filepath.Join(homeDir, ".ssh", "config") + "'",
	}
	for _, want := range wantLines {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output is missing %q:\n%s", want, out.String())
		}
	}
}

func TestRun_MovesExistingPathsAside(t *testing.T) {
	homeDir := t.TempDir()
	backupFile := writeBackup(t, buildBackup(t, defaultFiles(), defaultLocations()))

	if err := os.WriteFile(filepath.Join(homeDir, ".zshrc"), []byte("already here\n"), 0o644); err != nil {
		t.Fatalf("write existing .zshrc: %v", err)
	}

	if err := os.MkdirAll(filepath.Join(homeDir, ".ssh"), 0o700); err != nil {
		t.Fatalf("create existing .ssh: %v", err)
	}

	if err := os.WriteFile(filepath.Join(homeDir, ".ssh", "old_key"), []byte("old key"), 0o600); err != nil {
		t.Fatalf("write existing key: %v", err)
	}

	service, out := newService(homeDir)

	if err := service.Run(t.Context(), Options{BackupFile: backupFile}); err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	// The suffix is the date of the fake clock.
	if got := mustReadFile(t, filepath.Join(homeDir, ".zshrc_2026-12-06")); got != "already here\n" {
		t.Errorf("the copy of the existing .zshrc = %q, want its original contents", got)
	}

	if got := mustReadFile(t, filepath.Join(homeDir, ".ssh_2026-12-06", "old_key")); got != "old key" {
		t.Errorf("the copy of the existing key = %q, want its original contents", got)
	}

	if got := mustReadFile(t, filepath.Join(homeDir, ".zshrc")); got != "export EDITOR=vim\n" {
		t.Errorf(".zshrc = %q, want the backed up contents", got)
	}

	if _, err := os.Stat(filepath.Join(homeDir, ".ssh", "old_key")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the existing .ssh directory was merged rather than replaced: %v", err)
	}

	if !strings.Contains(out.String(), "exists. Creating backup to '") {
		t.Errorf("output does not mention the copy that was made:\n%s", out.String())
	}
}

func TestRun_RestoresLocationOutsideHome(t *testing.T) {
	homeDir := t.TempDir()
	target := filepath.Join(t.TempDir(), "tools", "settings.json")
	location := manifest.Location{
		Base: constants.ArchiveRootPrefix,
		Path: strings.TrimPrefix(filepath.ToSlash(target), "/"),
	}

	backupFile := writeBackup(t, buildBackup(
		t,
		map[string]string{location.ArchivePath(): `{"theme": "dark"}`},
		[]manifest.Location{location},
	))

	service, _ := newService(homeDir)

	if err := service.Run(t.Context(), Options{BackupFile: backupFile}); err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	if got := mustReadFile(t, target); got != `{"theme": "dark"}` {
		t.Errorf("restored file = %q, want the backed up contents", got)
	}
}

func TestRun_EncryptedBackup(t *testing.T) {
	encrypted := encryptBackup(t, buildBackup(t, defaultFiles(), defaultLocations()))

	tests := []struct {
		name     string
		password string
		prompter fakePrompter
		wantErr  error
	}{
		{
			name:     "password given",
			password: testPassword,
		},
		{
			name:     "password asked for on the terminal",
			prompter: fakePrompter{interactive: true, password: testPassword},
		},
		{
			name:     "wrong password",
			password: "not the password",
			wantErr:  encryption.ErrIncorrectPassword,
		},
		{
			name:    "no password and no terminal",
			wantErr: ErrPasswordRequired,
		},
		{
			name:     "empty answer on the terminal",
			prompter: fakePrompter{interactive: true},
			wantErr:  ErrPasswordRequired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			homeDir := t.TempDir()

			service, _ := newService(homeDir)
			service.Prompter = tt.prompter

			err := service.Run(t.Context(), Options{BackupFile: writeBackup(t, encrypted), Password: tt.password})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Run error = %v, want %v", err, tt.wantErr)
			}

			_, statErr := os.Stat(filepath.Join(homeDir, ".zshrc"))
			if restored := statErr == nil; restored != (tt.wantErr == nil) {
				t.Errorf("files restored = %t, want %t", restored, tt.wantErr == nil)
			}
		})
	}
}

func TestRun_DigestMismatch(t *testing.T) {
	homeDir := t.TempDir()

	// The archive holds one thing, and the manifest promises another.
	source := filepath.Join(t.TempDir(), "zshrc")
	if err := os.WriteFile(source, []byte("tampered\n"), 0o644); err != nil {
		t.Fatalf("write source: %v", err)
	}

	data := &bytes.Buffer{}

	builder := archive.NewBuilder(data)
	if _, err := builder.AddFile("home/.zshrc", source, nil); err != nil {
		t.Fatalf("archive file: %v", err)
	}

	encoded, err := manifest.Marshal(&manifest.Manifest{
		SchemaVersion: constants.ManifestSchemaVersion,
		Locations:     []manifest.Location{{Base: constants.ArchiveHomePrefix, Path: ".zshrc"}},
		Files:         map[string]string{"home/.zshrc": strings.Repeat("0", 64)},
	})
	if err != nil {
		t.Fatalf("encode manifest: %v", err)
	}

	if err := builder.AddBytes(constants.ManifestFileName, encoded); err != nil {
		t.Fatalf("archive manifest: %v", err)
	}

	if err := builder.Close(); err != nil {
		t.Fatalf("finish archive: %v", err)
	}

	drawn := &bytes.Buffer{}

	service, _ := newService(homeDir)
	service.Progress = progress.Config{Out: drawn, Force: true}

	err = service.Run(t.Context(), Options{BackupFile: writeBackup(t, data.Bytes())})
	if !errors.Is(err, ErrDigestMismatch) {
		t.Errorf("Run error = %v, want %v", err, ErrDigestMismatch)
	}

	if _, err := os.Stat(filepath.Join(homeDir, ".zshrc")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a file that failed verification was restored: %v", err)
	}

	// Extracting went well, and it is the check after it that failed.
	for _, want := range []string{progress.LabelExtracting, progress.LabelVerifying, "done", "failed"} {
		if !strings.Contains(drawn.String(), want) {
			t.Errorf("the progress lines are missing %q:\n%s", want, drawn.String())
		}
	}
}

func TestRun_UnsafeManifestName(t *testing.T) {
	homeDir := t.TempDir()
	data := &bytes.Buffer{}
	builder := archive.NewBuilder(data)

	// The manifest names a file outside of the directory the backup is extracted into.
	encoded, err := manifest.Marshal(&manifest.Manifest{
		SchemaVersion: constants.ManifestSchemaVersion,
		Locations:     []manifest.Location{{Base: constants.ArchiveHomePrefix, Path: ".zshrc"}},
		Files:         map[string]string{"../outside": strings.Repeat("0", 64)},
	})
	if err != nil {
		t.Fatalf("encode manifest: %v", err)
	}

	if err := builder.AddBytes(constants.ManifestFileName, encoded); err != nil {
		t.Fatalf("archive manifest: %v", err)
	}

	if err := builder.Close(); err != nil {
		t.Fatalf("finish archive: %v", err)
	}

	service, _ := newService(homeDir)

	err = service.Run(t.Context(), Options{BackupFile: writeBackup(t, data.Bytes())})
	if !errors.Is(err, ErrInvalidManifest) {
		t.Errorf("Run error = %v, want %v", err, ErrInvalidManifest)
	}

	if names := entryNames(t, homeDir); len(names) != 0 {
		t.Errorf("a backup with an unsafe manifest restored %v", names)
	}
}

func TestRun_ReportsProgress(t *testing.T) {
	plain := buildBackup(t, defaultFiles(), defaultLocations())
	labels := []string{progress.LabelDerivingKey, progress.LabelExtracting, progress.LabelVerifying}

	tests := []struct {
		name   string
		backup []byte
		opts   Options
		want   []string
	}{
		{
			name:   "unencrypted backup",
			backup: plain,
			want:   []string{progress.LabelExtracting, progress.LabelVerifying},
		},
		{
			name:   "encrypted backup",
			backup: encryptBackup(t, plain),
			opts:   Options{Password: testPassword},
			want:   labels,
		},
		{
			// A dry run still extracts and verifies the backup.
			name:   "dry run",
			backup: plain,
			opts:   Options{DryRun: true},
			want:   []string{progress.LabelExtracting, progress.LabelVerifying},
		},
		{
			name:   "progress switched off",
			backup: plain,
			opts:   Options{NoProgress: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			drawn := &bytes.Buffer{}

			service, out := newService(t.TempDir())
			service.Progress = progress.Config{Out: drawn, Force: true}

			tt.opts.BackupFile = writeBackup(t, tt.backup)

			if err := service.Run(t.Context(), tt.opts); err != nil {
				t.Fatalf("Run returned an error: %v", err)
			}

			for _, label := range labels {
				if got, want := strings.Contains(drawn.String(), label), slices.Contains(tt.want, label); got != want {
					t.Errorf("phase %q drawn = %t, want %t:\n%s", label, got, want, drawn.String())
				}
			}

			if strings.Contains(drawn.String(), "failed") {
				t.Errorf("a phase of a successful restore is drawn as failed:\n%s", drawn.String())
			}

			// The lines never end up among the messages.
			if strings.Contains(out.String(), progress.LabelExtracting) {
				t.Errorf("the messages hold progress lines:\n%s", out.String())
			}
		})
	}
}

func TestRun_LargeEncryptedBackup(t *testing.T) {
	homeDir := t.TempDir()

	// Enough to fill several of the chunks the cipher works in. The bytes are
	// random, from a fixed seed, so that compressing them does not shrink them
	// to less than one chunk.
	contents := make([]byte, 300_000)
	if _, err := rand.NewChaCha8([32]byte{}).Read(contents); err != nil {
		t.Fatalf("generate contents: %v", err)
	}

	files := defaultFiles()
	files["home/.zsh_history"] = string(contents)

	locations := append(defaultLocations(), manifest.Location{Base: constants.ArchiveHomePrefix, Path: ".zsh_history"})
	backupFile := writeBackup(t, encryptBackup(t, buildBackup(t, files, locations)))

	info, err := os.Stat(backupFile)
	if err != nil {
		t.Fatalf("stat backup: %v", err)
	}

	if info.Size() < 2*64*1024 {
		t.Fatalf("the backup is %d bytes, too small to span several chunks", info.Size())
	}

	service, _ := newService(homeDir)

	if err := service.Run(t.Context(), Options{BackupFile: backupFile, Password: testPassword}); err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	if got := mustReadFile(t, filepath.Join(homeDir, ".zsh_history")); got != string(contents) {
		t.Errorf("the restored file has %d bytes that differ from the %d backed up", len(got), len(contents))
	}
}

func TestRun_DamagedEncryptedBackup(t *testing.T) {
	homeDir := t.TempDir()

	encrypted := encryptBackup(t, buildBackup(t, defaultFiles(), defaultLocations()))
	encrypted[len(encrypted)-1] ^= 0xff

	service, _ := newService(homeDir)

	err := service.Run(t.Context(), Options{BackupFile: writeBackup(t, encrypted), Password: testPassword})
	if err == nil {
		t.Fatal("Run returned no error for a damaged backup")
	}

	if names := entryNames(t, homeDir); len(names) != 0 {
		t.Errorf("a damaged backup restored %v", names)
	}
}

func TestRun_CancelledContext(t *testing.T) {
	homeDir := t.TempDir()
	service, _ := newService(homeDir)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	backupFile := writeBackup(t, buildBackup(t, defaultFiles(), defaultLocations()))

	if err := service.Run(ctx, Options{BackupFile: backupFile}); !errors.Is(err, context.Canceled) {
		t.Errorf("Run error = %v, want %v", err, context.Canceled)
	}

	if names := entryNames(t, homeDir); len(names) != 0 {
		t.Errorf("an interrupted restore left %v in the home directory", names)
	}
}

func TestRun_InterruptedWhileExtracting(t *testing.T) {
	homeDir := t.TempDir()
	drawn := &bytes.Buffer{}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	service, _ := newService(homeDir)
	service.Progress = progress.Config{Out: drawn, Force: true}

	// The run is interrupted once the directory to extract into exists.
	files := &interruptingFiles{FileSystem: service.Files, cancel: cancel}
	service.Files = files

	backupFile := writeBackup(t, buildBackup(t, defaultFiles(), defaultLocations()))

	if err := service.Run(ctx, Options{BackupFile: backupFile}); !errors.Is(err, context.Canceled) {
		t.Errorf("Run error = %v, want %v", err, context.Canceled)
	}

	if files.tempDir == "" {
		t.Fatal("the restore never created a directory to extract into")
	}

	if _, err := os.Stat(files.tempDir); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("an interrupted restore left its extracted files behind: %v", err)
	}

	if names := entryNames(t, homeDir); len(names) != 0 {
		t.Errorf("an interrupted restore left %v in the home directory", names)
	}

	if !strings.Contains(drawn.String(), "failed") {
		t.Errorf("the interrupted phase is not drawn as failed:\n%s", drawn.String())
	}
}

func TestRun_Errors(t *testing.T) {
	archived := &bytes.Buffer{}

	builder := archive.NewBuilder(archived)
	if err := builder.AddBytes("unrelated.txt", []byte("no manifest here")); err != nil {
		t.Fatalf("archive file: %v", err)
	}

	if err := builder.Close(); err != nil {
		t.Fatalf("finish archive: %v", err)
	}

	withoutManifest := archived.Bytes()

	tests := []struct {
		name       string
		backupFile string
		wantErr    error
	}{
		{name: "no backup file", backupFile: "", wantErr: ErrBackupFileRequired},
		{name: "missing backup file", backupFile: filepath.Join(t.TempDir(), "missing.zip"), wantErr: os.ErrNotExist},
		{name: "not a ZIP archive", backupFile: writeBackup(t, []byte("plain text")), wantErr: archive.ErrNotZip},
		{name: "archive without a manifest", backupFile: writeBackup(t, withoutManifest), wantErr: archive.ErrFileNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, _ := newService(t.TempDir())

			if err := service.Run(t.Context(), Options{BackupFile: tt.backupFile}); !errors.Is(err, tt.wantErr) {
				t.Errorf("Run error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestNewService_WiresEveryDependency(t *testing.T) {
	service := NewService()

	if service.Cipher == nil || service.Env == nil || service.Executables == nil || service.Files == nil ||
		service.Out == nil || service.Progress.Out == nil || service.Prompter == nil {
		t.Errorf("NewService left a dependency unset: %+v", service)
	}

	if service.Env.HomeDir() == "" || service.Env.User() == "" || service.Env.OperatingSystem() == "" {
		t.Error("the default environment returned an empty value")
	}

	if service.Env.Now().IsZero() {
		t.Error("the default environment returned a zero time")
	}
}
