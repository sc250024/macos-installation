package locations

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sc250024/macos-installation/internal/constants"
	"github.com/sc250024/macos-installation/internal/filesys"
)

var errStat = errors.New("permission denied")

// --- Fakes ---

type fakeEnvironment struct {
	homeDir string
}

func (f fakeEnvironment) HomeDir() string { return f.homeDir }
func (f fakeEnvironment) User() string    { return "test-user" }

// failingFileSystem cannot inspect any path.
type failingFileSystem struct{}

func (failingFileSystem) Stat(_ string) (os.FileInfo, error) {
	return nil, errStat
}

// --- Helpers ---

// newService returns a Service that inspects homeDir on the real filesystem,
// along with the buffer that captures its output.
func newService(homeDir string) (*Service, *bytes.Buffer) {
	out := &bytes.Buffer{}

	return &Service{
		Env:   fakeEnvironment{homeDir: homeDir},
		Files: filesys.OS{},
		Out:   out,
	}, out
}

// newHome creates a home directory in which one default location is a file,
// one is a directory, and the rest are missing.
func newHome(t *testing.T) string {
	t.Helper()

	homeDir := t.TempDir()

	if err := os.WriteFile(filepath.Join(homeDir, ".zshrc"), []byte("contents"), 0o644); err != nil {
		t.Fatalf("write .zshrc: %v", err)
	}

	if err := os.Mkdir(filepath.Join(homeDir, ".ssh"), 0o700); err != nil {
		t.Fatalf("create .ssh: %v", err)
	}

	return homeDir
}

// --- Tests ---

func TestRun_CSVListsEveryDefaultLocation(t *testing.T) {
	homeDir := newHome(t)
	service, out := newService(homeDir)

	if err := service.Run(t.Context(), Options{Format: constants.TableFormatCSV}); err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")

	// One header line, then one line per default location.
	if len(lines) != len(constants.DefaultBackupLocationNames)+1 {
		t.Fatalf("got %d lines, want %d:\n%s", len(lines), len(constants.DefaultBackupLocationNames)+1, out.String())
	}

	wantLines := []string{
		"Location,Path Type,Exists",
		filepath.Join(homeDir, ".zshrc") + ",File,✅",
		filepath.Join(homeDir, ".ssh") + ",Directory,✅",
		filepath.Join(homeDir, ".vimrc") + ",N/A,❌",
	}
	for _, want := range wantLines {
		if !strings.Contains(out.String(), want+"\n") {
			t.Errorf("output is missing the line %q:\n%s", want, out.String())
		}
	}
}

func TestRun_PrintsHeadingForTables(t *testing.T) {
	tests := []struct {
		name        string
		format      string
		wantHeading bool
	}{
		{name: "default format", format: "", wantHeading: true},
		{name: "markdown", format: constants.TableFormatMarkdown, wantHeading: true},
		{name: "csv", format: constants.TableFormatCSV, wantHeading: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, out := newService(newHome(t))

			if err := service.Run(t.Context(), Options{Format: tt.format}); err != nil {
				t.Fatalf("Run returned an error: %v", err)
			}

			heading := "==> Printing backup files / folders for user 'test-user'"
			if got := strings.Contains(out.String(), heading); got != tt.wantHeading {
				t.Errorf("heading printed = %t, want %t:\n%s", got, tt.wantHeading, out.String())
			}
		})
	}
}

func TestRun_EveryDocumentedFormatRenders(t *testing.T) {
	for _, format := range constants.TableFormats {
		t.Run(format, func(t *testing.T) {
			homeDir := newHome(t)
			service, out := newService(homeDir)

			if err := service.Run(t.Context(), Options{Format: format}); err != nil {
				t.Fatalf("Run returned an error: %v", err)
			}

			if !strings.Contains(out.String(), filepath.Join(homeDir, ".zshrc")) {
				t.Errorf("output does not list a default location:\n%s", out.String())
			}
		})
	}
}

func TestRun_MarkdownTable(t *testing.T) {
	service, out := newService(newHome(t))

	if err := service.Run(t.Context(), Options{Format: constants.TableFormatMarkdown}); err != nil {
		t.Fatalf("Run returned an error: %v", err)
	}

	if !strings.Contains(out.String(), "| Location | Path Type | Exists |") {
		t.Errorf("output is not a Markdown table:\n%s", out.String())
	}
}

func TestRun_UnknownFormat(t *testing.T) {
	service, _ := newService(newHome(t))

	err := service.Run(t.Context(), Options{Format: "spreadsheet"})
	if !errors.Is(err, ErrUnknownFormat) {
		t.Fatalf("Run error = %v, want %v", err, ErrUnknownFormat)
	}

	if !strings.Contains(err.Error(), constants.TableFormatMarkdown) {
		t.Errorf("error %q does not list the supported formats", err)
	}
}

func TestRun_StatFailure(t *testing.T) {
	service, _ := newService(t.TempDir())
	service.Files = failingFileSystem{}

	if err := service.Run(t.Context(), Options{}); !errors.Is(err, errStat) {
		t.Errorf("Run error = %v, want %v", err, errStat)
	}
}

func TestNewService_WiresEveryDependency(t *testing.T) {
	service := NewService()

	if service.Env == nil || service.Files == nil || service.Out == nil {
		t.Errorf("NewService left a dependency unset: %+v", service)
	}

	if service.Env.HomeDir() == "" || service.Env.User() == "" {
		t.Error("the default environment returned an empty value")
	}
}
