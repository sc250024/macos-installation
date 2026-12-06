package manifest

import "time"

// Location is one backed up file or directory. Paths are stored relative to a
// base rather than absolute, so that a backup can be restored for a user whose
// home directory is somewhere else.
type Location struct {
	// Base says what Path is relative to: the home directory, or the filesystem root.
	Base string `json:"base"`
	// Path is the slash-separated path beneath Base.
	Path string `json:"path"`
}

// Manifest describes the contents of a backup archive. It is stored inside the
// archive, and restore uses it to verify and place every file.
type Manifest struct {
	// SchemaVersion is the version of this document's layout.
	SchemaVersion int `json:"schemaVersion"`
	// CreatedAt is when the backup was taken.
	CreatedAt time.Time `json:"createdAt"`
	// Hostname is the machine the backup was taken on.
	Hostname string `json:"hostname"`
	// ToolVersion is the version of the application that took the backup.
	ToolVersion string `json:"toolVersion"`
	// User is the user the backup was taken for.
	User string `json:"user"`
	// HomeDir is that user's home directory at the time.
	HomeDir string `json:"homeDir"`
	// Locations lists the files and directories that were backed up.
	Locations []Location `json:"locations"`
	// Files maps the archive path of every stored file to its SHA-256 digest.
	Files map[string]string `json:"files"`
}
