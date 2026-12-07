//go:build integration

// Package integration runs the macos-install binary end to end. Every test
// gives the binary a temporary home directory, so nothing in the home directory
// of whoever runs the suite is read or changed.
package integration

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	// ageHeader starts every encrypted backup file.
	ageHeader = "age-encryption.org/v1\n"
	// testPassword encrypts the backups of the tests.
	testPassword = "correct horse battery staple"
	// zipHeader starts every unencrypted backup file.
	zipHeader = "PK"
)

func TestMain(m *testing.M) {
	os.Exit(runSuite(m))
}

// runSuite builds the binary once, runs the tests against it, and returns the
// exit code of the suite.
func runSuite(m *testing.M) int {
	buildDir, err := os.MkdirTemp("", "macos-install-integration-*")
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "integration: create build directory: %v\n", err)

		return 1
	}

	defer func() { _ = os.RemoveAll(buildDir) }()

	binary = filepath.Join(buildDir, "macos-install")

	// The tests run in the directory of this package, two levels below the
	// main package at the root of the repository.
	build := exec.CommandContext(context.Background(), "go", "build", "-o", binary, filepath.Join("..", ".."))
	if output, err := build.CombinedOutput(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "integration: build binary: %v\n%s", err, output)

		return 1
	}

	return m.Run()
}

func TestVersion(t *testing.T) {
	got := mustRun(t, newHome(t), "version")

	assertContains(t, got.stdout, "macos-install", "GitCommit", "GoVersion")
}

func TestPrintBackupLocations(t *testing.T) {
	home := newSeededHome(t)

	got := mustRun(t, home, "print-backup-locations", "--format", "csv")

	assertContains(t, got.stdout,
		"Location,Path Type,Exists\n",
		filepath.Join(home, ".zshrc")+",File,✅\n",
		filepath.Join(home, ".ssh")+",Directory,✅\n",
		filepath.Join(home, ".jump")+",N/A,❌\n",
	)
}

func TestBackup_DryRunIsTheDefault(t *testing.T) {
	home := newSeededHome(t)
	backupFile := filepath.Join(t.TempDir(), "backup.zip")

	got := mustRun(t, home, "backup", "--backup-file", backupFile)

	assertContains(t, got.stdout,
		"[DRY-RUN] Creating backup file 'backup.zip' of the following locations:",
		"- "+filepath.Join(home, ".ssh"),
		"- "+filepath.Join(home, ".zshrc"),
	)
	assertMissing(t, backupFile)
}

func TestBackupAndRestore(t *testing.T) {
	home := newSeededHome(t)
	backupFile := filepath.Join(t.TempDir(), "backup.zip")

	got := mustRun(t, home, "backup", "--backup-file", backupFile, "--dry-run=false")
	assertContains(t, got.stdout, "Backup written to '")

	if contents := readFile(t, backupFile); !strings.HasPrefix(contents, zipHeader) {
		t.Fatal("a backup made without a password is not a ZIP archive")
	}

	assertMode(t, backupFile, 0o600)

	newMachine := newHome(t)

	got = mustRun(t, newMachine, "restore", "--backup-file", backupFile, "--dry-run=false")
	assertContains(t, got.stdout, "Git configuration written to '", "SSH configuration written to '")

	assertRestored(t, newMachine)
}

func TestBackupAndRestore_Encrypted(t *testing.T) {
	home := newSeededHome(t)
	backupFile := filepath.Join(t.TempDir(), "backup.zip")
	encryptedFile := backupFile + ".enc"

	mustRun(t, home, "backup", "--backup-file", backupFile, "--password", testPassword, "--dry-run=false")

	assertMissing(t, backupFile)

	if contents := readFile(t, encryptedFile); !strings.HasPrefix(contents, ageHeader) {
		t.Fatal("a backup made with a password is not encrypted")
	}

	newMachine := newHome(t)

	t.Run("without the password", func(t *testing.T) {
		got := run(t, newMachine, nil, "restore", "--backup-file", encryptedFile, "--dry-run=false")

		if got.exitCode != 1 {
			t.Errorf("exit code = %d, want 1", got.exitCode)
		}

		assertContains(t, got.stderr, "a password must be specified")
		assertMissing(t, filepath.Join(newMachine, ".zshrc"))
	})

	t.Run("with the wrong password", func(t *testing.T) {
		got := run(t, newMachine, nil,
			"restore", "--backup-file", encryptedFile, "--password", "wrong", "--dry-run=false")

		if got.exitCode != 1 {
			t.Errorf("exit code = %d, want 1", got.exitCode)
		}

		assertContains(t, got.stderr, "password was incorrect")
		assertMissing(t, filepath.Join(newMachine, ".zshrc"))
	})

	t.Run("with the password", func(t *testing.T) {
		mustRun(t, newMachine, "restore", "--backup-file", encryptedFile, "--password", testPassword, "--dry-run=false")

		assertRestored(t, newMachine)
	})
}

func TestRestore_DryRunIsTheDefault(t *testing.T) {
	home := newSeededHome(t)
	backupFile := filepath.Join(t.TempDir(), "backup.zip")

	mustRun(t, home, "backup", "--backup-file", backupFile, "--dry-run=false")

	newMachine := newHome(t)

	got := mustRun(t, newMachine, "restore", "--backup-file", backupFile)

	assertContains(t, got.stdout,
		"[DRY-RUN] Moving '",
		"' to '"+filepath.Join(newMachine, ".zshrc")+"'",
		"[DRY-RUN] Writing Git configuration to '"+filepath.Join(newMachine, ".gitconfig")+"'",
		"[DRY-RUN] Writing SSH configuration to '"+filepath.Join(newMachine, ".ssh", "config")+"'",
	)

	entries, err := os.ReadDir(newMachine)
	if err != nil {
		t.Fatalf("read home directory: %v", err)
	}

	if len(entries) != 0 {
		t.Errorf("a dry run left %d entries in the home directory", len(entries))
	}
}

func TestRestore_KeepsWhatItReplaces(t *testing.T) {
	home := newSeededHome(t)
	backupFile := filepath.Join(t.TempDir(), "backup.zip")

	mustRun(t, home, "backup", "--backup-file", backupFile, "--dry-run=false")

	newMachine := newHome(t)
	writeFile(t, filepath.Join(newMachine, ".zshrc"), "the shell configuration of the new machine\n")

	got := mustRun(t, newMachine, "restore", "--backup-file", backupFile, "--dry-run=false")
	assertContains(t, got.stdout, "Path '"+filepath.Join(newMachine, ".zshrc")+"' exists. Creating backup to '")

	if contents := readFile(t, filepath.Join(newMachine, ".zshrc")); contents != seedFiles[".zshrc"] {
		t.Errorf("restored .zshrc = %q, want %q", contents, seedFiles[".zshrc"])
	}

	// The copy is named after the day of the restore, so it is found by pattern.
	copies, err := filepath.Glob(filepath.Join(newMachine, ".zshrc_*"))
	if err != nil {
		t.Fatalf("look for the copy of .zshrc: %v", err)
	}

	if len(copies) != 1 {
		t.Fatalf("found %d dated copies of .zshrc, want 1", len(copies))
	}

	if contents := readFile(t, copies[0]); contents != "the shell configuration of the new machine\n" {
		t.Errorf("the dated copy holds %q", contents)
	}
}

func TestBackup_ExtraLocations(t *testing.T) {
	home := newSeededHome(t)
	backupFile := filepath.Join(t.TempDir(), "backup.zip")

	// One extra location lies inside the home directory, and one outside of it.
	notes := filepath.Join(home, "notes.txt")
	writeFile(t, notes, "remember the milk\n")

	outside := filepath.Join(newHome(t), "etc")
	writeFile(t, filepath.Join(outside, "settings.conf"), "verbose = true\n")

	mustRun(t, home, "backup", "-b", backupFile, "-l", notes, "-l", outside, "--dry-run=false")

	if err := os.RemoveAll(outside); err != nil {
		t.Fatalf("remove extra location: %v", err)
	}

	newMachine := newHome(t)

	mustRun(t, newMachine, "restore", "-b", backupFile, "--dry-run=false")

	// A location inside the home directory follows the home directory ...
	if contents := readFile(t, filepath.Join(newMachine, "notes.txt")); contents != "remember the milk\n" {
		t.Errorf("restored notes.txt = %q", contents)
	}

	// ... and one outside of it returns to where it was.
	if contents := readFile(t, filepath.Join(outside, "settings.conf")); contents != "verbose = true\n" {
		t.Errorf("restored settings.conf = %q", contents)
	}
}

func TestBackup_MissingExtraLocation(t *testing.T) {
	home := newSeededHome(t)
	backupFile := filepath.Join(t.TempDir(), "backup.zip")

	got := run(t, home, nil, "backup", "-b", backupFile, "-l", filepath.Join(home, "missing"), "--dry-run=false")

	if got.exitCode != 1 {
		t.Errorf("exit code = %d, want 1", got.exitCode)
	}

	assertContains(t, got.stderr, "Error:", "missing")
	assertMissing(t, backupFile)
}

func TestEncryptAndDecrypt(t *testing.T) {
	home := newSeededHome(t)
	backupFile := filepath.Join(t.TempDir(), "backup.zip")
	encryptedFile := backupFile + ".enc"

	mustRun(t, home, "backup", "--backup-file", backupFile, "--dry-run=false")

	original := readFile(t, backupFile)

	got := mustRun(t, home, "encrypt", "--backup-file", backupFile, "--password", testPassword)
	assertContains(t, got.stdout, "Encrypted file written to '"+encryptedFile+"'")

	if contents := readFile(t, encryptedFile); !strings.HasPrefix(contents, ageHeader) {
		t.Fatal("the encrypted file is not encrypted")
	}

	// Encrypting leaves the original in place. It is removed here, so that
	// decrypting has to bring it back.
	assertExists(t, backupFile)

	if err := os.Remove(backupFile); err != nil {
		t.Fatalf("remove backup file: %v", err)
	}

	t.Run("with the wrong password", func(t *testing.T) {
		got := run(t, home, nil, "decrypt", "--backup-file", encryptedFile, "--password", "wrong")

		if got.exitCode != 1 {
			t.Errorf("exit code = %d, want 1", got.exitCode)
		}

		assertContains(t, got.stderr, "password was incorrect")
		assertMissing(t, backupFile)
	})

	t.Run("with the password", func(t *testing.T) {
		got := mustRun(t, home, "decrypt", "--backup-file", encryptedFile, "--password", testPassword)
		assertContains(t, got.stdout, "Decrypted file written to '"+backupFile+"'")

		if decrypted := readFile(t, backupFile); decrypted != original {
			t.Error("the decrypted file differs from the original backup")
		}
	})
}

func TestEncrypt_RejectsAnEncryptedFile(t *testing.T) {
	home := newSeededHome(t)
	backupFile := filepath.Join(t.TempDir(), "backup.zip")

	mustRun(t, home, "backup", "--backup-file", backupFile, "--password", testPassword, "--dry-run=false")

	got := run(t, home, nil, "encrypt", "--backup-file", backupFile+".enc", "--password", testPassword)

	if got.exitCode != 1 {
		t.Errorf("exit code = %d, want 1", got.exitCode)
	}

	assertContains(t, got.stderr, "already encrypted")
}

func TestDecrypt_RejectsAnUnencryptedFile(t *testing.T) {
	home := newSeededHome(t)
	backupFile := filepath.Join(t.TempDir(), "backup.zip")

	mustRun(t, home, "backup", "--backup-file", backupFile, "--dry-run=false")

	got := run(t, home, nil, "decrypt", "--backup-file", backupFile, "--password", testPassword)

	if got.exitCode != 1 {
		t.Errorf("exit code = %d, want 1", got.exitCode)
	}

	assertContains(t, got.stderr, "not encrypted")
}

func TestProgress_NothingIsDrawnWithoutATerminal(t *testing.T) {
	home := newSeededHome(t)
	backupFile := filepath.Join(t.TempDir(), "backup.zip")
	encryptedFile := backupFile + ".enc"

	// The tests read standard error through a pipe. Progress is only drawn on a
	// terminal, and a command that succeeds has nothing else to say there.
	assertQuiet := func(got result) {
		t.Helper()

		if got.stderr != "" {
			t.Errorf("standard error holds %q, want nothing", got.stderr)
		}

		for _, label := range []string{"Scanning", "Deriving key", "Archiving", "Encrypting", "Decrypting", "Extracting"} {
			if strings.Contains(got.stdout, label) {
				t.Errorf("standard output holds the progress line %q:\n%s", label, got.stdout)
			}
		}
	}

	assertQuiet(mustRun(t, home, "backup", "-b", backupFile, "--dry-run=false"))
	assertQuiet(mustRun(t, home, "encrypt", "-b", backupFile, "-p", testPassword))
	assertQuiet(mustRun(t, home, "decrypt", "-b", encryptedFile, "-p", testPassword))
	assertQuiet(mustRun(t, newHome(t), "restore", "-b", encryptedFile, "-p", testPassword, "--dry-run=false"))
	assertQuiet(mustRun(t, home, "backup", "-b", backupFile, "-p", testPassword, "--dry-run=false"))
}

func TestNoProgress_FlagAndVariable(t *testing.T) {
	home := newSeededHome(t)
	backupFile := filepath.Join(t.TempDir(), "backup.zip")

	got := mustRun(t, home, "backup", "--help")
	assertContains(t, got.stdout, "--no-progress", "MACOS_INSTALL_NO_PROGRESS")

	// The flag is accepted before and after the command.
	mustRun(t, home, "--no-progress", "backup", "-b", backupFile, "--dry-run=false")
	mustRun(t, home, "encrypt", "-b", backupFile, "-p", testPassword, "--no-progress")

	if err := os.Remove(backupFile); err != nil {
		t.Fatalf("remove backup file: %v", err)
	}

	env := []string{"MACOS_INSTALL_NO_PROGRESS=true"}

	got = run(t, home, env, "decrypt", "-b", backupFile+".enc", "-p", testPassword)
	if got.exitCode != 0 {
		t.Fatalf("decrypt exited with %d:\n%s%s", got.exitCode, got.stdout, got.stderr)
	}

	newMachine := newHome(t)

	got = run(t, newMachine, env, "restore", "-b", backupFile, "--dry-run=false")
	if got.exitCode != 0 {
		t.Fatalf("restore exited with %d:\n%s%s", got.exitCode, got.stdout, got.stderr)
	}

	assertRestored(t, newMachine)

	// A value that is neither true nor false is refused.
	got = run(t, home, []string{"MACOS_INSTALL_NO_PROGRESS=maybe"}, "backup", "-b", backupFile, "--dry-run=false")
	if got.exitCode != 1 {
		t.Errorf("exit code = %d, want 1", got.exitCode)
	}

	assertContains(t, got.stderr, "MACOS_INSTALL_NO_PROGRESS")
}

func TestBackupFiles_NoTemporaryFileIsLeftBehind(t *testing.T) {
	home := newSeededHome(t)
	backupDir := t.TempDir()
	backupFile := filepath.Join(backupDir, "backup.zip")
	encryptedFile := backupFile + ".enc"

	mustRun(t, home, "backup", "-b", backupFile, "--dry-run=false")
	assertEntries(t, backupDir, "backup.zip")

	mustRun(t, home, "encrypt", "-b", backupFile, "-p", testPassword)
	assertEntries(t, backupDir, "backup.zip", "backup.zip.enc")

	// Writing a file that exists replaces it, and leaves nothing else.
	mustRun(t, home, "decrypt", "-b", encryptedFile, "-p", testPassword)
	mustRun(t, home, "backup", "-b", backupFile, "-p", testPassword, "--dry-run=false")
	assertEntries(t, backupDir, "backup.zip", "backup.zip.enc")

	if err := os.Remove(backupFile); err != nil {
		t.Fatalf("remove backup file: %v", err)
	}

	t.Run("decrypt with the wrong password", func(t *testing.T) {
		got := run(t, home, nil, "decrypt", "-b", encryptedFile, "-p", "wrong")
		if got.exitCode != 1 {
			t.Errorf("exit code = %d, want 1", got.exitCode)
		}

		assertEntries(t, backupDir, "backup.zip.enc")
	})

	t.Run("encrypt an encrypted file", func(t *testing.T) {
		got := run(t, home, nil, "encrypt", "-b", encryptedFile, "-p", testPassword)
		if got.exitCode != 1 {
			t.Errorf("exit code = %d, want 1", got.exitCode)
		}

		assertEntries(t, backupDir, "backup.zip.enc")
	})

	t.Run("decrypt a damaged file", func(t *testing.T) {
		// The damage is at the very end, so it is only found once the file
		// has been decrypted up to there.
		damaged := []byte(readFile(t, encryptedFile))
		damaged[len(damaged)-1] ^= 0xff

		if err := os.WriteFile(encryptedFile, damaged, 0o600); err != nil {
			t.Fatalf("damage the encrypted file: %v", err)
		}

		got := run(t, home, nil, "decrypt", "-b", encryptedFile, "-p", testPassword)
		if got.exitCode != 1 {
			t.Errorf("exit code = %d, want 1", got.exitCode)
		}

		assertContains(t, got.stderr, "Error:", "backup.zip.enc")
		assertEntries(t, backupDir, "backup.zip.enc")
	})

	t.Run("back up into a directory that does not exist", func(t *testing.T) {
		got := run(t, home, nil, "backup", "-b", filepath.Join(backupDir, "missing", "backup.zip"), "--dry-run=false")
		if got.exitCode != 1 {
			t.Errorf("exit code = %d, want 1", got.exitCode)
		}

		assertEntries(t, backupDir, "backup.zip.enc")
	})
}

func TestEnvironmentVariables_SetFlags(t *testing.T) {
	home := newSeededHome(t)
	backupFile := filepath.Join(t.TempDir(), "backup.zip")

	env := []string{
		"MACOS_INSTALL_BACKUP_FILE=" + backupFile,
		"MACOS_INSTALL_DRY_RUN=false",
		"MACOS_INSTALL_PASSWORD=" + testPassword,
	}

	got := run(t, home, env, "backup")
	if got.exitCode != 0 {
		t.Fatalf("backup exited with %d:\n%s%s", got.exitCode, got.stdout, got.stderr)
	}

	assertExists(t, backupFile+".enc")

	// A flag on the command line wins over the variable.
	env[0] = "MACOS_INSTALL_BACKUP_FILE=" + backupFile + ".enc"
	newMachine := newHome(t)

	got = run(t, newMachine, env, "restore", "--dry-run=true")
	if got.exitCode != 0 {
		t.Fatalf("restore exited with %d:\n%s%s", got.exitCode, got.stdout, got.stderr)
	}

	assertContains(t, got.stdout, "[DRY-RUN] Moving '")
	assertMissing(t, filepath.Join(newMachine, ".zshrc"))
}

func TestMissingRequiredFlag(t *testing.T) {
	got := run(t, newHome(t), nil, "backup")

	if got.exitCode != 1 {
		t.Errorf("exit code = %d, want 1", got.exitCode)
	}

	assertContains(t, got.stderr, `required flag(s) "backup-file" not set`)
}
