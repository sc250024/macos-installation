package cmd

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/sc250024/macos-installation/internal/command/backup"
	"github.com/sc250024/macos-installation/internal/command/decrypt"
	"github.com/sc250024/macos-installation/internal/command/encrypt"
	"github.com/sc250024/macos-installation/internal/command/locations"
	"github.com/sc250024/macos-installation/internal/command/restore"
	"github.com/sc250024/macos-installation/internal/constants"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

const (
	// flagBackupFile names the flag that holds the path of the backup file.
	flagBackupFile = "backup-file"
	// flagDebug names the flag that enables debug logging.
	flagDebug = "debug"
	// flagDryRun names the flag that turns a command into a description of itself.
	flagDryRun = "dry-run"
	// flagExtraLocation names the flag that adds a location to a backup.
	flagExtraLocation = "extra-location"
	// flagFormat names the flag that selects a table format.
	flagFormat = "format"
	// flagHelp names the help flag that cobra adds to every command.
	flagHelp = "help"
	// flagNoProgress names the flag that turns the progress bars off.
	flagNoProgress = "no-progress"
	// flagPassword names the flag that holds the password of a backup file.
	flagPassword = "password"
	// flagVersion names the flag that prints the version information.
	flagVersion = "version"

	// stringArrayType is the type pflag reports for a flag that may be repeated.
	stringArrayType = "stringArray"
)

// must panics when a command's own wiring fails. Flag registration errors mean the
// command declaration disagrees with itself — a required flag that was never defined,
// or a completion registered twice — so they are programming errors that cannot be
// recovered from at runtime and would otherwise be discovered by a user.
func must(err error) {
	if err != nil {
		panic(err)
	}
}

// defaultRunners returns the runners that are wired to the production services.
func defaultRunners() runners {
	return runners{
		backup:    backup.NewService().Run,
		decrypt:   decrypt.NewService().Run,
		encrypt:   encrypt.NewService().Run,
		locations: locations.NewService().Run,
		restore:   restore.NewService().Run,
	}
}

// envName returns the name of the environment variable that sets the flag, such
// as MACOS_INSTALL_BACKUP_FILE for --backup-file.
func envName(flagName string) string {
	return constants.EnvPrefix + "_" + strings.ToUpper(strings.ReplaceAll(flagName, "-", "_"))
}

// withEnv returns the usage text of a flag, followed by the environment variable
// that sets the same flag.
func withEnv(flagName, usage string) string {
	return fmt.Sprintf("%s (env: %s)", usage, envName(flagName))
}

// hasEnvironmentVariable reports whether the flag can be set from the
// environment. The flags that ask for help or for the version say what to print
// once, so there is nothing to gain from leaving them switched on.
func hasEnvironmentVariable(flagName string) bool {
	return flagName != flagHelp && flagName != flagVersion
}

// bindEnvironment gives every flag of cmd that was not set on the command line
// the value of its environment variable, when there is one. A flag therefore
// takes its value from the command line, then the environment, then its default.
func bindEnvironment(cmd *cobra.Command) error {
	env := viper.New()
	env.SetEnvPrefix(constants.EnvPrefix)
	env.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))
	env.AutomaticEnv()

	var bindErr error

	cmd.Flags().VisitAll(func(flag *pflag.Flag) {
		if bindErr != nil || flag.Changed || !hasEnvironmentVariable(flag.Name) || !env.IsSet(flag.Name) {
			return
		}

		bindErr = setFromEnvironment(cmd.Flags(), flag, env.GetString(flag.Name))
	})

	return bindErr
}

// setFromEnvironment sets the flag to the value of its environment variable. A
// flag that may be repeated takes a list of values, separated the way the
// entries of PATH are.
func setFromEnvironment(flags *pflag.FlagSet, flag *pflag.Flag, value string) error {
	values := []string{value}
	if flag.Value.Type() == stringArrayType {
		values = filepath.SplitList(value)
	}

	for _, item := range values {
		if err := flags.Set(flag.Name, item); err != nil {
			return fmt.Errorf("apply environment variable %s: %w", envName(flag.Name), err)
		}
	}

	return nil
}

// configureLogging sets up logrus, which reports to standard error.
func configureLogging(debug bool) {
	log.SetFormatter(&log.TextFormatter{FullTimestamp: true})
	log.SetLevel(log.InfoLevel)

	if debug {
		log.SetLevel(log.DebugLevel)
	}
}

// prefixCompletionFunc completes against a fixed set of values, which covers every flag
// whose allowed values are a constant list.
func prefixCompletionFunc(
	values []string,
) func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
	return func(_ *cobra.Command, _ []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		var matches []string

		for _, value := range values {
			if strings.HasPrefix(value, toComplete) {
				matches = append(matches, value)
			}
		}

		return matches, cobra.ShellCompDirectiveNoFileComp
	}
}
