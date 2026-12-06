package manifest

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/sc250024/macos-installation/internal/constants"
)

const testHomeDir = "/Users/someone"

func TestNewLocation(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		want    Location
		wantErr error
	}{
		{
			name: "file inside the home directory",
			path: "/Users/someone/.zshrc",
			want: Location{Base: constants.ArchiveHomePrefix, Path: ".zshrc"},
		},
		{
			name: "nested path inside the home directory",
			path: "/Users/someone/.ssh/config",
			want: Location{Base: constants.ArchiveHomePrefix, Path: ".ssh/config"},
		},
		{
			name: "path outside the home directory",
			path: "/opt/tools/settings.json",
			want: Location{Base: constants.ArchiveRootPrefix, Path: "opt/tools/settings.json"},
		},
		{
			name: "sibling whose name starts with the home directory",
			path: "/Users/someone-else/.zshrc",
			want: Location{Base: constants.ArchiveRootPrefix, Path: "Users/someone-else/.zshrc"},
		},
		{
			name:    "the home directory itself",
			path:    "/Users/someone",
			wantErr: ErrLocationIsHomeDir,
		},
		{
			name:    "the filesystem root",
			path:    "/",
			wantErr: ErrLocationIsRoot,
		},
		{
			name:    "relative path",
			path:    ".zshrc",
			wantErr: ErrLocationNotAbsolute,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewLocation(tt.path, testHomeDir)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewLocation error = %v, want %v", err, tt.wantErr)
			}

			if got != tt.want {
				t.Errorf("NewLocation = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestLocation_ArchivePath(t *testing.T) {
	location := Location{Base: constants.ArchiveHomePrefix, Path: ".ssh/config"}

	if got := location.ArchivePath(); got != "home/.ssh/config" {
		t.Errorf("ArchivePath = %q, want %q", got, "home/.ssh/config")
	}
}

func TestLocation_RestorePath(t *testing.T) {
	tests := []struct {
		name     string
		location Location
		want     string
	}{
		{
			name:     "home location follows the new home directory",
			location: Location{Base: constants.ArchiveHomePrefix, Path: ".ssh/config"},
			want:     "/Users/new-user/.ssh/config",
		},
		{
			name:     "root location keeps its absolute path",
			location: Location{Base: constants.ArchiveRootPrefix, Path: "opt/tools/settings.json"},
			want:     "/opt/tools/settings.json",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.location.RestorePath("/Users/new-user"); got != tt.want {
				t.Errorf("RestorePath = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLocation_Validate(t *testing.T) {
	tests := []struct {
		name     string
		location Location
		wantErr  bool
	}{
		{name: "home location", location: Location{Base: "home", Path: ".zshrc"}},
		{name: "root location", location: Location{Base: "root", Path: "opt/tools"}},
		{name: "unknown base", location: Location{Base: "elsewhere", Path: ".zshrc"}, wantErr: true},
		{name: "empty path", location: Location{Base: "home", Path: ""}, wantErr: true},
		{name: "path escaping its base", location: Location{Base: "home", Path: "../other/.zshrc"}, wantErr: true},
		{name: "absolute path", location: Location{Base: "home", Path: "/etc/passwd"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.location.Validate()
			if tt.wantErr && !errors.Is(err, ErrInvalidLocation) {
				t.Errorf("Validate error = %v, want %v", err, ErrInvalidLocation)
			}

			if !tt.wantErr && err != nil {
				t.Errorf("Validate returned an unexpected error: %v", err)
			}
		})
	}
}

func TestMarshalParse_RoundTrip(t *testing.T) {
	original := &Manifest{
		SchemaVersion: constants.ManifestSchemaVersion,
		CreatedAt:     time.Date(2026, time.December, 6, 20, 0, 0, 0, time.UTC),
		Hostname:      "laptop",
		ToolVersion:   "1.2.3",
		User:          "someone",
		HomeDir:       testHomeDir,
		Locations: []Location{
			{Base: constants.ArchiveHomePrefix, Path: ".zshrc"},
			{Base: constants.ArchiveRootPrefix, Path: "opt/tools"},
		},
		Files: map[string]string{
			"home/.zshrc":       "abc",
			"root/opt/tools/a":  "def",
			"root/opt/tools/b":  "123",
			"home/.ssh/id_test": "456",
		},
	}

	data, err := Marshal(original)
	if err != nil {
		t.Fatalf("Marshal returned an error: %v", err)
	}

	for _, key := range []string{`"schemaVersion"`, `"createdAt"`, `"hostname"`, `"toolVersion"`, `"homeDir"`} {
		if !strings.Contains(string(data), key) {
			t.Errorf("encoded manifest is missing the key %s:\n%s", key, data)
		}
	}

	parsed, err := Parse(data)
	if err != nil {
		t.Fatalf("Parse returned an error: %v", err)
	}

	if !reflect.DeepEqual(parsed, original) {
		t.Errorf("round trip changed the manifest:\n got %+v\nwant %+v", parsed, original)
	}
}

func TestParse_Errors(t *testing.T) {
	tests := []struct {
		name    string
		data    string
		wantErr error
	}{
		{
			name:    "unsupported schema version",
			data:    `{"schemaVersion": 99}`,
			wantErr: ErrUnsupportedSchemaVersion,
		},
		{
			name:    "missing schema version",
			data:    `{}`,
			wantErr: ErrUnsupportedSchemaVersion,
		},
		{
			name:    "location escaping the home directory",
			data:    `{"schemaVersion": 1, "locations": [{"base": "home", "path": "../../etc"}]}`,
			wantErr: ErrInvalidLocation,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Parse([]byte(tt.data)); !errors.Is(err, tt.wantErr) {
				t.Errorf("Parse error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestParse_InvalidJSON(t *testing.T) {
	if _, err := Parse([]byte("not json")); err == nil {
		t.Error("Parse returned no error for invalid JSON")
	}
}
