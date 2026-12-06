package constants

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestDefaultBackupLocations(t *testing.T) {
	homeDir := filepath.Join(string(filepath.Separator), "Users", "someone")

	locations := DefaultBackupLocations(homeDir)

	if len(locations) != len(DefaultBackupLocationNames) {
		t.Fatalf("got %d locations, want %d", len(locations), len(DefaultBackupLocationNames))
	}

	for index, name := range DefaultBackupLocationNames {
		want := filepath.Join(homeDir, name)
		if locations[index] != want {
			t.Errorf("location %d = %q, want %q", index, locations[index], want)
		}
	}
}

func TestDefaultBackupLocationNames_AreRelative(t *testing.T) {
	for _, name := range DefaultBackupLocationNames {
		if !filepath.IsLocal(name) {
			t.Errorf("default backup location %q must be relative to the home directory", name)
		}
	}
}

func TestTableFormats_ContainDefault(t *testing.T) {
	if !slices.Contains(TableFormats, DefaultTableFormat) {
		t.Errorf("TableFormats %v does not contain the default %q", TableFormats, DefaultTableFormat)
	}
}

func TestUserVariables_AreSet(t *testing.T) {
	if CurrentUser == "" {
		t.Error("CurrentUser is empty")
	}

	if UserHomeDir == "" {
		t.Error("UserHomeDir is empty")
	}
}
