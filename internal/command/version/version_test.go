package version

import (
	"bytes"
	"strings"
	"testing"

	"github.com/sc250024/macos-installation/internal/constants"
)

func TestPrintVersion(t *testing.T) {
	var out bytes.Buffer

	PrintVersion(&out, BuildInfo{
		Version:      "1.2.3",
		GitCommit:    "abcdef0",
		BuildDate:    "2026-12-06T20:00:00Z",
		GitTreeState: "clean",
		BuiltBy:      "goreleaser",
	})

	wantValues := []string{
		constants.ApplicationName,
		constants.ApplicationWebsite,
		"1.2.3",
		"abcdef0",
		"2026-12-06T20:00:00Z",
		"clean",
		"goreleaser",
	}

	for _, want := range wantValues {
		if !strings.Contains(out.String(), want) {
			t.Errorf("version output is missing %q:\n%s", want, out.String())
		}
	}
}

func TestASCIIArt_IsEmbedded(t *testing.T) {
	if strings.TrimSpace(asciiArt) == "" {
		t.Error("the ASCII logo is empty")
	}
}
