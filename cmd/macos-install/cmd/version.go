package cmd

import (
	_ "embed"

	"github.com/sc250024/macos-installation/internal/command/version"
	"github.com/spf13/cobra"
)

//go:embed long-description/version.md
var versionLong string

var (
	// Version is the semantic version, set via ldflags at build time by GoReleaser.
	Version = "dev"
	// GitCommit is the git commit SHA, set via ldflags at build time by GoReleaser.
	GitCommit = "unknown"
	// GitTreeState is "clean" or "dirty", set via ldflags at build time by GoReleaser.
	GitTreeState = "unknown"
	// BuildDate is the build timestamp, set via ldflags at build time by GoReleaser.
	BuildDate = "unknown"
	// BuiltBy identifies who built the binary, set via ldflags at build time by GoReleaser.
	BuiltBy = "unknown"
)

func buildInfo() version.BuildInfo {
	return version.BuildInfo{
		Version:      Version,
		GitCommit:    GitCommit,
		BuildDate:    BuildDate,
		GitTreeState: GitTreeState,
		BuiltBy:      BuiltBy,
	}
}

// newVersionCmd builds the version command.
func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version information",
		Long:  versionLong,
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			version.PrintVersion(cmd.OutOrStdout(), buildInfo())
		},
	}
}
