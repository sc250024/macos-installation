package cmd

import (
	_ "embed"

	"github.com/sc250024/macos-installation/internal/command/restore"
	"github.com/spf13/cobra"
)

//go:embed long-description/restore.md
var restoreLong string

// newRestoreCmd builds the restore command.
func newRestoreCmd(run runners, global *globalOptions) *cobra.Command {
	var opts restore.Options

	cmd := &cobra.Command{
		Use:   "restore",
		Short: "Restore a backup file, then write the Git and SSH configuration",
		Long:  restoreLong,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			opts.DryRun = global.dryRun
			opts.NoProgress = global.noProgress

			return run.restore(cmd.Context(), opts)
		},
	}

	cmd.Flags().StringVarP(
		&opts.BackupFile, flagBackupFile, "b", "",
		withEnv(flagBackupFile, "Path of the backup file to restore"),
	)
	cmd.Flags().StringVarP(
		&opts.Password, flagPassword, "p", "",
		withEnv(flagPassword, "Password of an encrypted backup; asked for when omitted"),
	)

	must(cmd.MarkFlagRequired(flagBackupFile))

	return cmd
}
