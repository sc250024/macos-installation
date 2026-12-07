// Package cmd defines the macos-install command line interface. It only turns
// flags and environment variables into options; the work itself is done by the
// packages under internal/command.
package cmd

import (
	_ "embed"
	"os"

	"github.com/sc250024/macos-installation/internal/command/version"
	"github.com/sc250024/macos-installation/internal/constants"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

//go:embed long-description/root.md
var rootLong string

// Execute runs the command line interface, and exits with a non-zero status
// when the command fails. This is called by main.main().
func Execute() {
	if err := GetRootCmd().Execute(); err != nil {
		os.Exit(1)
	}
}

// GetRootCmd returns the root command, wired to the production services. It is
// also used to generate the documentation.
func GetRootCmd() *cobra.Command {
	return newRootCmd(defaultRunners())
}

// newRootCmd builds the base command and all of its child commands.
func newRootCmd(run runners) *cobra.Command {
	var (
		global      = &globalOptions{}
		showVersion bool
	)

	root := &cobra.Command{
		Use:          constants.ApplicationName,
		Short:        constants.ApplicationDescription,
		Long:         rootLong,
		SilenceUsage: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			return rootPersistentPreRunE(cmd, global)
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			// Handle --version flag when called on root command
			if showVersion {
				version.PrintVersion(cmd.OutOrStdout(), buildInfo())

				return nil
			}

			// Default behavior: show help
			return cmd.Help()
		},
	}

	root.PersistentFlags().BoolVar(&global.debug, flagDebug, false, withEnv(flagDebug, "Enable debug logging"))
	root.PersistentFlags().BoolVar(
		&global.dryRun, flagDryRun, true,
		withEnv(flagDryRun, "Only show what would be done; pass --dry-run=false to make changes"),
	)
	root.PersistentFlags().BoolVar(
		&global.noProgress, flagNoProgress, false,
		withEnv(flagNoProgress, "Do not draw progress bars; they are only ever drawn on a terminal"),
	)

	// Version flag (using -V to mirror the other tools built from this scaffolding)
	root.Flags().BoolVarP(&showVersion, flagVersion, "V", false, "Print version information")

	root.AddCommand(
		newBackupCmd(run, global),
		newDecryptCmd(run, global),
		newEncryptCmd(run, global),
		newPrintBackupLocationsCmd(run),
		newRestoreCmd(run, global),
		newVersionCmd(),
	)

	return root
}

// rootPersistentPreRunE is executed before any command runs.
func rootPersistentPreRunE(cmd *cobra.Command, global *globalOptions) error {
	// Apply the environment first, because it may be what turns debug logging on.
	if err := bindEnvironment(cmd); err != nil {
		return err
	}

	configureLogging(global.debug)

	log.Debugf("Starting command: %s (dry-run: %t)", cmd.CommandPath(), global.dryRun)

	return nil
}
