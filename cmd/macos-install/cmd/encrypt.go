package cmd

import (
	_ "embed"

	"github.com/sc250024/macos-installation/internal/command/encrypt"
	"github.com/spf13/cobra"
)

//go:embed long-description/encrypt.md
var encryptLong string

// newEncryptCmd builds the encrypt command.
func newEncryptCmd(run runners, global *globalOptions) *cobra.Command {
	var opts encrypt.Options

	cmd := &cobra.Command{
		Use:   "encrypt",
		Short: "Encrypt an unencrypted backup file",
		Long:  encryptLong,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			opts.NoProgress = global.noProgress

			return run.encrypt(cmd.Context(), opts)
		},
	}

	cmd.Flags().StringVarP(
		&opts.BackupFile, flagBackupFile, "b", "",
		withEnv(flagBackupFile, "Path of the backup file to encrypt"),
	)
	cmd.Flags().StringVarP(
		&opts.Password, flagPassword, "p", "",
		withEnv(flagPassword, "Password to encrypt the backup with; asked for when omitted"),
	)

	must(cmd.MarkFlagRequired(flagBackupFile))

	return cmd
}
