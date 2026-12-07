package cmd

import (
	_ "embed"

	"github.com/sc250024/macos-installation/internal/command/backup"
	"github.com/spf13/cobra"
)

//go:embed long-description/backup.md
var backupLong string

// newBackupCmd builds the backup command.
func newBackupCmd(run runners, global *globalOptions) *cobra.Command {
	var opts backup.Options

	cmd := &cobra.Command{
		Use:   "backup",
		Short: "Back up the default locations, and any extra ones, into a single file",
		Long:  backupLong,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			opts.DryRun = global.dryRun
			opts.NoProgress = global.noProgress
			opts.ToolVersion = Version

			return run.backup(cmd.Context(), opts)
		},
	}

	cmd.Flags().StringVarP(
		&opts.BackupFile, flagBackupFile, "b", "",
		withEnv(flagBackupFile, "Path of the backup file to create"),
	)
	cmd.Flags().StringArrayVarP(
		&opts.ExtraLocations, flagExtraLocation, "l", nil,
		withEnv(flagExtraLocation, "Extra file or directory to back up; may be repeated"),
	)
	cmd.Flags().StringVarP(
		&opts.Password, flagPassword, "p", "",
		withEnv(flagPassword, "Password to encrypt the backup with; asked for when omitted"),
	)

	must(cmd.MarkFlagRequired(flagBackupFile))

	return cmd
}
