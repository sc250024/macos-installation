package cmd

import (
	_ "embed"

	"github.com/sc250024/macos-installation/internal/command/decrypt"
	"github.com/spf13/cobra"
)

//go:embed long-description/decrypt.md
var decryptLong string

// newDecryptCmd builds the decrypt command.
func newDecryptCmd(run runners, global *globalOptions) *cobra.Command {
	var opts decrypt.Options

	cmd := &cobra.Command{
		Use:   "decrypt",
		Short: "Decrypt an encrypted backup file",
		Long:  decryptLong,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			opts.NoProgress = global.noProgress

			return run.decrypt(cmd.Context(), opts)
		},
	}

	cmd.Flags().StringVarP(
		&opts.BackupFile, flagBackupFile, "b", "",
		withEnv(flagBackupFile, "Path of the backup file to decrypt"),
	)
	cmd.Flags().StringVarP(
		&opts.Password, flagPassword, "p", "",
		withEnv(flagPassword, "Password of the encrypted backup; asked for when omitted"),
	)

	must(cmd.MarkFlagRequired(flagBackupFile))

	return cmd
}
