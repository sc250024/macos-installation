//go:build integration

package integration

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// binary is the path of the macos-install binary under test. TestMain builds it.
var binary string

// result holds what one run of the binary printed and how it exited.
type result struct {
	stdout   string
	stderr   string
	exitCode int
}

// seedFiles are the files of the home directory that the tests back up, keyed
// by their path relative to it.
var seedFiles = map[string]string{
	".gitconfig":             "[user]\n\tname = Somebody Else\n",
	".ssh/config":            "Host old-machine\n",
	".ssh/id_ed25519":        "not a real private key\n",
	".ssh/id_ed25519.pub":    "not a real public key\n",
	".vim/colors/theme.vim":  "colorscheme theme\n",
	".vim/plugin/plugin.vim": "let g:loaded = 1\n",
	".zshrc":                 "export EDITOR=vim\n",
}

// run executes the binary with args for the user whose home directory is home.
// The environment holds nothing else, so that a MACOS_INSTALL_ variable in the
// developer's shell cannot change the outcome. Standard input is not a
// terminal, which means that the binary never stops to ask for a password.
func run(t *testing.T, home string, env []string, args ...string) result {
	t.Helper()

	var stdout, stderr bytes.Buffer

	command := exec.CommandContext(t.Context(), binary, args...)
	command.Stdout = &stdout
	command.Stderr = &stderr

	command.Env = append([]string{
		"HOME=" + home,
		"NO_COLOR=1",
		"PATH=" + os.Getenv("PATH"),
		"TMPDIR=" + t.TempDir(),
	}, env...)

	exitCode := 0

	if err := command.Run(); err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			t.Fatalf("run %s %s: %v", binary, strings.Join(args, " "), err)
		}

		exitCode = exitErr.ExitCode()
	}

	return result{stdout: stdout.String(), stderr: stderr.String(), exitCode: exitCode}
}

// mustRun executes the binary and fails the test when it does not exit with 0.
func mustRun(t *testing.T, home string, args ...string) result {
	t.Helper()

	got := run(t, home, nil, args...)
	if got.exitCode != 0 {
		t.Fatalf("macos-install %s exited with %d:\n%s%s",
			strings.Join(args, " "), got.exitCode, got.stdout, got.stderr)
	}

	return got
}

// newHome returns an empty home directory.
func newHome(t *testing.T) string {
	t.Helper()

	// macOS reaches its temporary directory through a symbolic link, and the
	// binary reports resolved paths.
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("resolve home directory: %v", err)
	}

	return home
}

// newSeededHome returns a home directory that holds seedFiles.
func newSeededHome(t *testing.T) string {
	t.Helper()

	home := newHome(t)

	for name, contents := range seedFiles {
		writeFile(t, filepath.Join(home, filepath.FromSlash(name)), contents)
	}

	return home
}

// writeFile writes contents to path, creating the directories that lead to it.
func writeFile(t *testing.T, path, contents string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create directory for %s: %v", path, err)
	}

	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// readFile returns the contents of path.
func readFile(t *testing.T, path string) string {
	t.Helper()

	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	return string(contents)
}

// entryNames returns the names of everything in dir, hidden files included, in
// lexical order.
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

// assertEntries fails the test when dir holds anything other than want. It
// counts hidden files, which is what a temporary file left behind would be.
func assertEntries(t *testing.T, dir string, want ...string) {
	t.Helper()

	if got := entryNames(t, dir); !slices.Equal(got, want) {
		t.Errorf("%s holds %v, want %v", dir, got, want)
	}
}

// assertExists fails the test when path does not exist.
func assertExists(t *testing.T, path string) {
	t.Helper()

	if _, err := os.Stat(path); err != nil {
		t.Errorf("%s should exist: %v", path, err)
	}
}

// assertMissing fails the test when path exists.
func assertMissing(t *testing.T, path string) {
	t.Helper()

	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("%s should not exist (stat error: %v)", path, err)
	}
}

// assertContains fails the test when text does not contain every one of wants.
func assertContains(t *testing.T, text string, wants ...string) {
	t.Helper()

	for _, want := range wants {
		if !strings.Contains(text, want) {
			t.Errorf("output is missing %q:\n%s", want, text)
		}
	}
}

// assertMode fails the test when the permission bits of path differ from want.
func assertMode(t *testing.T, path string, want os.FileMode) {
	t.Helper()

	info, err := os.Stat(path)
	if err != nil {
		t.Errorf("stat %s: %v", path, err)

		return
	}

	if got := info.Mode().Perm(); got != want {
		t.Errorf("mode of %s = %o, want %o", path, got, want)
	}
}

// assertRestored fails the test when home does not hold what a restore of a
// backup of seedFiles leaves behind: the backed up files, and a Git and SSH
// configuration that were written for home instead of copied from the backup.
func assertRestored(t *testing.T, home string) {
	t.Helper()

	for name, want := range seedFiles {
		// Both of these are replaced by a generated configuration.
		if name == ".gitconfig" || name == ".ssh/config" {
			continue
		}

		if got := readFile(t, filepath.Join(home, filepath.FromSlash(name))); got != want {
			t.Errorf("restored %s = %q, want %q", name, got, want)
		}
	}

	gitConfig := readFile(t, filepath.Join(home, ".gitconfig"))
	assertContains(t, gitConfig, "[alias]", home)

	if strings.Contains(gitConfig, "Somebody Else") {
		t.Errorf("the Git configuration was copied from the backup:\n%s", gitConfig)
	}

	sshConfig := readFile(t, filepath.Join(home, ".ssh", "config"))
	assertContains(t, sshConfig, "Host *", "IdentityFile "+filepath.Join(home, ".ssh", "id_ed25519"))

	assertMode(t, filepath.Join(home, ".gitconfig"), 0o644)
	assertMode(t, filepath.Join(home, ".ssh"), 0o700)
	assertMode(t, filepath.Join(home, ".ssh", "config"), 0o640)
	assertMode(t, filepath.Join(home, ".ssh", "id_ed25519"), 0o600)
}
