package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sc250024/macos-installation/cmd/macos-install/cmd"
	"github.com/sc250024/macos-installation/internal/constants"
)

func TestGenMarkdownTreeCustom_WritesOneFilePerCommand(t *testing.T) {
	docsDir := t.TempDir()

	if err := genMarkdownTreeCustom(cmd.GetRootCmd(), docsDir); err != nil {
		t.Fatalf("genMarkdownTreeCustom returned an error: %v", err)
	}

	wantFiles := []string{
		"macos-install.md",
		"macos-install_backup.md",
		"macos-install_decrypt.md",
		"macos-install_encrypt.md",
		"macos-install_print-backup-locations.md",
		"macos-install_restore.md",
		"macos-install_version.md",
	}

	for _, name := range wantFiles {
		if _, err := os.Stat(filepath.Join(docsDir, name)); err != nil {
			t.Errorf("documentation file %s was not written: %v", name, err)
		}
	}
}

func TestGenMarkdownTreeCustom_DocumentsFlags(t *testing.T) {
	docsDir := t.TempDir()

	if err := genMarkdownTreeCustom(cmd.GetRootCmd(), docsDir); err != nil {
		t.Fatalf("genMarkdownTreeCustom returned an error: %v", err)
	}

	contents, err := os.ReadFile(filepath.Join(docsDir, "macos-install_backup.md"))
	if err != nil {
		t.Fatalf("read documentation: %v", err)
	}

	wantValues := []string{
		"## macos-install backup",
		"### Synopsis",
		"--backup-file",
		"### Options inherited from parent commands",
		"--dry-run",
		"[macos-install](macos-install.md)",
	}

	for _, want := range wantValues {
		if !strings.Contains(string(contents), want) {
			t.Errorf("documentation is missing %q", want)
		}
	}
}

func TestSanitizeFlagUsage(t *testing.T) {
	usage := "--backup-file string   Path (default " + filepath.Join(constants.UserHomeDir, "backup.zip") + ")"

	got := sanitizeFlagUsage(usage)
	want := "--backup-file string   Path (default " + filepath.Join("$HOME", "backup.zip") + ")"

	if got != want {
		t.Errorf("sanitizeFlagUsage = %q, want %q", got, want)
	}
}

func TestCreateIndex(t *testing.T) {
	indexPath := filepath.Join(t.TempDir(), "README.md")
	files := []string{"docs/macos-install.md", "docs/macos-install_backup.md", "docs/README.md"}

	if err := createIndex(indexPath, files); err != nil {
		t.Fatalf("createIndex returned an error: %v", err)
	}

	contents, err := os.ReadFile(indexPath)
	if err != nil {
		t.Fatalf("read index: %v", err)
	}

	wantValues := []string{
		"- [macos-install](macos-install.md)",
		"- [macos-install backup](macos-install_backup.md)",
	}

	for _, want := range wantValues {
		if !strings.Contains(string(contents), want) {
			t.Errorf("index is missing %q:\n%s", want, contents)
		}
	}

	if strings.Contains(string(contents), "(README.md)") {
		t.Errorf("index links to itself:\n%s", contents)
	}
}
