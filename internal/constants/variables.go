package constants

import (
	"path/filepath"

	"github.com/sc250024/macos-installation/internal/filesys"
)

var (
	// CurrentUser is the name of the user running the application.
	CurrentUser = filesys.GetCurrentUser()
	// UserHomeDir is the current user's home directory.
	UserHomeDir = filesys.GetUserHomeDir()

	// DefaultBackupLocationNames lists the files and directories that are always
	// backed up when they exist, relative to the home directory.
	DefaultBackupLocationNames = []string{
		".git-template",
		".gitconfig",
		".gitignore_global",
		".gnupg",
		".jump",
		".ssh",
		".vim",
		".vimrc",
		".zprofile",
		".zsh_history",
		".zshrc",
		"iterm2-colors",
		"iterm2-prefs",
	}
	// TableFormats lists the supported table formats, in the order they are documented.
	TableFormats = []string{
		DefaultTableFormat,
		"bold",
		"colored-bright",
		"colored-dark",
		"double",
		"light",
		"rounded",
		TableFormatMarkdown,
		TableFormatCSV,
	}
)

// DefaultBackupLocations returns the default backup locations as absolute paths under homeDir.
func DefaultBackupLocations(homeDir string) []string {
	locations := make([]string, 0, len(DefaultBackupLocationNames))
	for _, name := range DefaultBackupLocationNames {
		locations = append(locations, filepath.Join(homeDir, name))
	}

	return locations
}
