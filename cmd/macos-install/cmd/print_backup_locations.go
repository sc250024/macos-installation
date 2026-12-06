package cmd

import (
	_ "embed"
	"strings"

	"github.com/sc250024/macos-installation/internal/command/locations"
	"github.com/sc250024/macos-installation/internal/constants"
	"github.com/spf13/cobra"
)

//go:embed long-description/print_backup_locations.md
var printBackupLocationsLong string

// newPrintBackupLocationsCmd builds the print-backup-locations command.
func newPrintBackupLocationsCmd(run runners) *cobra.Command {
	var opts locations.Options

	cmd := &cobra.Command{
		Use:   "print-backup-locations",
		Short: "Print the locations that every backup includes",
		Long:  printBackupLocationsLong,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return run.locations(cmd.Context(), opts)
		},
	}

	cmd.Flags().StringVarP(
		&opts.Format, flagFormat, "f", constants.DefaultTableFormat,
		withEnv(flagFormat, "Table format: "+strings.Join(constants.TableFormats, ", ")),
	)

	must(cmd.RegisterFlagCompletionFunc(flagFormat, prefixCompletionFunc(constants.TableFormats)))

	return cmd
}
