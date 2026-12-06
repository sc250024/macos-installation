// Package constants defines shared application names, paths, and settings.
package constants

import "os"

const (
	// ApplicationDescription is the one-line description of the application.
	ApplicationDescription = "Back up and restore a macOS development environment"
	// ApplicationName is the name of the application.
	ApplicationName = "macos-install"
	// ApplicationWebsite is the website URL of the application.
	ApplicationWebsite = "https://github.com/sc250024/macos-installation"
	// ArchiveHomePrefix is the archive directory holding paths from inside the home directory.
	ArchiveHomePrefix = "home"
	// ArchiveRootPrefix is the archive directory holding paths from outside the home directory.
	ArchiveRootPrefix = "root"
	// BackupFilePerm is the mode of a written backup file. A backup holds SSH and
	// GPG keys, so only its owner may read it.
	BackupFilePerm os.FileMode = 0o600
	// BackupSuffixTimeFormat is the date layout appended to a path that restore moves aside.
	BackupSuffixTimeFormat = "2006-01-02"
	// DecryptedFileExtension is appended to a decrypted file whose name lacks EncryptedFileExtension.
	DecryptedFileExtension = ".dec"
	// DefaultTableFormat is the table format used when none is supplied.
	DefaultTableFormat = "default"
	// DirPerm is the mode of directories created to hold restored paths.
	DirPerm os.FileMode = 0o755
	// DryRunPrefix starts every line that describes an action a dry run did not take.
	DryRunPrefix = "[DRY-RUN] "
	// EncryptedFileExtension is appended to the name of an encrypted backup file.
	EncryptedFileExtension = ".enc"
	// EnvPrefix is the prefix of the environment variables that set flags.
	EnvPrefix = "MACOS_INSTALL"
	// FallbackGPGPath is the gpg binary written to the Git configuration when gpg is not on PATH.
	FallbackGPGPath = "/usr/local/bin/gpg"
	// FallbackSopsPath is the sops binary written to the Git configuration when sops is not on PATH.
	FallbackSopsPath = "/opt/homebrew/bin/sops"
	// GitConfigFileName is the name of the Git configuration file in the home directory.
	GitConfigFileName = ".gitconfig"
	// GitConfigPerm is the mode of the rendered Git configuration file.
	GitConfigPerm os.FileMode = 0o644
	// GPGBinary is the name of the gpg executable looked up on PATH.
	GPGBinary = "gpg"
	// ManifestFileName is the name of the manifest stored at the root of a backup archive.
	ManifestFileName = "manifest.json"
	// ManifestSchemaVersion is the manifest schema this version reads and writes.
	ManifestSchemaVersion = 1
	// OSDarwin is the runtime.GOOS value for macOS.
	OSDarwin = "darwin"
	// SopsBinary is the name of the sops executable looked up on PATH.
	SopsBinary = "sops"
	// SSHConfigFileName is the name of the SSH client configuration file inside SSHDirName.
	SSHConfigFileName = "config"
	// SSHConfigPerm is the mode of the rendered SSH client configuration file.
	SSHConfigPerm os.FileMode = 0o640
	// SSHDirName is the name of the SSH directory in the home directory.
	SSHDirName = ".ssh"
	// SSHDirPerm is the mode of the SSH directory.
	SSHDirPerm os.FileMode = 0o700
	// SSHKeyMarker is the file name fragment that identifies an SSH key.
	SSHKeyMarker = "id_"
	// SSHKeyPerm is the mode of SSH keys.
	SSHKeyPerm os.FileMode = 0o600
	// TableFormatCSV renders the table as comma-separated values.
	TableFormatCSV = "csv"
	// TableFormatMarkdown renders the table as Markdown.
	TableFormatMarkdown = "markdown"
)
