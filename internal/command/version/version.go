// Package version prints build and version information.
package version

import (
	_ "embed"
	"fmt"
	"io"

	goversion "github.com/caarlos0/go-version"
	"github.com/sc250024/macos-installation/internal/constants"
)

//go:embed ascii-logo.txt
var asciiArt string

// PrintVersion writes the version information to out, including the version
// number, git commit, build date, and Go runtime info.
func PrintVersion(out io.Writer, info BuildInfo) {
	versionInfo := goversion.GetVersionInfo(
		goversion.WithAppDetails(
			constants.ApplicationName,
			constants.ApplicationDescription,
			constants.ApplicationWebsite,
		),
		goversion.WithASCIIName(asciiArt),
		func(i *goversion.Info) {
			i.GitCommit = info.GitCommit
			i.GitTreeState = info.GitTreeState
			i.BuildDate = info.BuildDate
			i.GitVersion = info.Version
			i.BuiltBy = info.BuiltBy
		})

	_, _ = fmt.Fprint(out, versionInfo)
}
