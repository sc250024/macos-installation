package cmd

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/sc250024/macos-installation/internal/command/backup"
	"github.com/sc250024/macos-installation/internal/command/decrypt"
	"github.com/sc250024/macos-installation/internal/command/encrypt"
	"github.com/sc250024/macos-installation/internal/command/locations"
	"github.com/sc250024/macos-installation/internal/command/restore"
	"github.com/spf13/cobra"
)

// --- Fakes ---

// recorder stands in for the services, and remembers the options that the
// command line handed to each of them.
type recorder struct {
	backup    []backup.Options
	decrypt   []decrypt.Options
	encrypt   []encrypt.Options
	locations []locations.Options
	restore   []restore.Options
	// err is returned by every runner.
	err error
}

// runners returns runners that record their options instead of doing any work.
func (r *recorder) runners() runners {
	return runners{
		backup: func(_ context.Context, opts backup.Options) error {
			r.backup = append(r.backup, opts)

			return r.err
		},
		decrypt: func(_ context.Context, opts decrypt.Options) error {
			r.decrypt = append(r.decrypt, opts)

			return r.err
		},
		encrypt: func(_ context.Context, opts encrypt.Options) error {
			r.encrypt = append(r.encrypt, opts)

			return r.err
		},
		locations: func(_ context.Context, opts locations.Options) error {
			r.locations = append(r.locations, opts)

			return r.err
		},
		restore: func(_ context.Context, opts restore.Options) error {
			r.restore = append(r.restore, opts)

			return r.err
		},
	}
}

// --- Helpers ---

// execute runs the command line with args against rec, and returns everything
// that was printed.
func execute(t *testing.T, rec *recorder, args ...string) (string, error) {
	t.Helper()

	var out bytes.Buffer

	root := newRootCmd(rec.runners())
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)

	err := root.ExecuteContext(t.Context())

	return out.String(), err
}

// --- Tests ---

func TestEnvName(t *testing.T) {
	tests := []struct {
		flagName string
		want     string
	}{
		{flagName: "debug", want: "MACOS_INSTALL_DEBUG"},
		{flagName: "dry-run", want: "MACOS_INSTALL_DRY_RUN"},
		{flagName: "no-progress", want: "MACOS_INSTALL_NO_PROGRESS"},
		{flagName: "backup-file", want: "MACOS_INSTALL_BACKUP_FILE"},
	}

	for _, tt := range tests {
		t.Run(tt.flagName, func(t *testing.T) {
			if got := envName(tt.flagName); got != tt.want {
				t.Errorf("envName(%q) = %q, want %q", tt.flagName, got, tt.want)
			}
		})
	}
}

func TestWithEnv(t *testing.T) {
	got := withEnv("backup-file", "Path of the backup file")
	want := "Path of the backup file (env: MACOS_INSTALL_BACKUP_FILE)"

	if got != want {
		t.Errorf("withEnv = %q, want %q", got, want)
	}
}

func TestHasEnvironmentVariable(t *testing.T) {
	tests := []struct {
		flagName string
		want     bool
	}{
		{flagName: "backup-file", want: true},
		{flagName: "dry-run", want: true},
		{flagName: "help", want: false},
		{flagName: "version", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.flagName, func(t *testing.T) {
			if got := hasEnvironmentVariable(tt.flagName); got != tt.want {
				t.Errorf("hasEnvironmentVariable(%q) = %t, want %t", tt.flagName, got, tt.want)
			}
		})
	}
}

func TestMust(t *testing.T) {
	t.Run("no error", func(_ *testing.T) {
		must(nil)
	})

	t.Run("error", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Error("must did not panic on an error")
			}
		}()

		must(errors.New("the wiring is wrong"))
	})
}

func TestPrefixCompletionFunc(t *testing.T) {
	complete := prefixCompletionFunc([]string{"default", "double", "light"})

	got, directive := complete(nil, nil, "d")

	if want := []string{"default", "double"}; !slices.Equal(got, want) {
		t.Errorf("completions = %v, want %v", got, want)
	}

	if directive != cobra.ShellCompDirectiveNoFileComp {
		t.Errorf("directive = %v, want %v", directive, cobra.ShellCompDirectiveNoFileComp)
	}
}

func TestDefaultRunners_WiresEveryCommand(t *testing.T) {
	run := defaultRunners()

	if run.backup == nil || run.decrypt == nil || run.encrypt == nil || run.locations == nil || run.restore == nil {
		t.Error("defaultRunners left a command without a runner")
	}
}
