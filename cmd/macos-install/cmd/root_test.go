package cmd

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/sc250024/macos-installation/internal/command/backup"
	"github.com/sc250024/macos-installation/internal/command/decrypt"
	"github.com/sc250024/macos-installation/internal/command/encrypt"
	"github.com/sc250024/macos-installation/internal/command/locations"
	"github.com/sc250024/macos-installation/internal/command/restore"
	"github.com/sc250024/macos-installation/internal/constants"
)

var errRunner = errors.New("the service failed")

func TestRoot_PrintsHelpWithoutACommand(t *testing.T) {
	out, err := execute(t, &recorder{})
	if err != nil {
		t.Fatalf("execute returned an error: %v", err)
	}

	for _, want := range []string{"backup", "decrypt", "encrypt", "print-backup-locations", "restore", "version"} {
		if !strings.Contains(out, want) {
			t.Errorf("help does not mention the %q command:\n%s", want, out)
		}
	}
}

func TestRoot_VersionFlagAndCommand(t *testing.T) {
	for _, args := range [][]string{{"--version"}, {"-V"}, {"version"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			out, err := execute(t, &recorder{}, args...)
			if err != nil {
				t.Fatalf("execute returned an error: %v", err)
			}

			for _, want := range []string{constants.ApplicationName, "GitCommit", Version} {
				if !strings.Contains(out, want) {
					t.Errorf("version output is missing %q:\n%s", want, out)
				}
			}
		})
	}
}

func TestRoot_EveryCommandIsDocumented(t *testing.T) {
	root := newRootCmd((&recorder{}).runners())

	if strings.TrimSpace(root.Long) == "" {
		t.Error("the root command has no long description")
	}

	for _, command := range root.Commands() {
		if strings.TrimSpace(command.Short) == "" || strings.TrimSpace(command.Long) == "" {
			t.Errorf("the %q command is missing a description", command.Name())
		}
	}
}

func TestRoot_UnknownCommand(t *testing.T) {
	if _, err := execute(t, &recorder{}, "reinstall"); err == nil {
		t.Error("execute returned no error for an unknown command")
	}
}

func TestBackup_PassesFlagsToTheService(t *testing.T) {
	rec := &recorder{}

	_, err := execute(t, rec, "backup", "-b", "backup.zip", "-l", "/opt/one", "-l", "/opt/two", "-p", "secret")
	if err != nil {
		t.Fatalf("execute returned an error: %v", err)
	}

	want := backup.Options{
		BackupFile:     "backup.zip",
		DryRun:         true,
		ExtraLocations: []string{"/opt/one", "/opt/two"},
		Password:       "secret",
		ToolVersion:    Version,
	}

	if len(rec.backup) != 1 {
		t.Fatalf("the backup service ran %d times, want 1", len(rec.backup))
	}

	got := rec.backup[0]
	if got.BackupFile != want.BackupFile || got.DryRun != want.DryRun || got.Password != want.Password ||
		got.ToolVersion != want.ToolVersion || !slices.Equal(got.ExtraLocations, want.ExtraLocations) {
		t.Errorf("backup options = %+v, want %+v", got, want)
	}
}

func TestDryRun_DefaultsToTrueAndCanBeSwitchedOff(t *testing.T) {
	tests := []struct {
		name string
		args []string
		env  string
		want bool
	}{
		{name: "default", args: []string{"backup", "-b", "backup.zip"}, want: true},
		{name: "flag after the command", args: []string{"backup", "-b", "backup.zip", "--dry-run=false"}, want: false},
		{name: "flag before the command", args: []string{"--dry-run=false", "backup", "-b", "backup.zip"}, want: false},
		{name: "environment variable", args: []string{"backup", "-b", "backup.zip"}, env: "false", want: false},
		{
			name: "flag wins over the environment variable",
			args: []string{"backup", "-b", "backup.zip", "--dry-run=true"},
			env:  "false",
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.env != "" {
				t.Setenv("MACOS_INSTALL_DRY_RUN", tt.env)
			}

			rec := &recorder{}

			if _, err := execute(t, rec, tt.args...); err != nil {
				t.Fatalf("execute returned an error: %v", err)
			}

			if got := rec.backup[0].DryRun; got != tt.want {
				t.Errorf("DryRun = %t, want %t", got, tt.want)
			}
		})
	}
}

func TestNoProgress_ReachesEveryCommandThatDrawsProgress(t *testing.T) {
	// noProgress returns what the one service that ran was told about progress.
	noProgress := func(t *testing.T, rec *recorder) bool {
		t.Helper()

		switch {
		case len(rec.backup) == 1:
			return rec.backup[0].NoProgress
		case len(rec.decrypt) == 1:
			return rec.decrypt[0].NoProgress
		case len(rec.encrypt) == 1:
			return rec.encrypt[0].NoProgress
		case len(rec.restore) == 1:
			return rec.restore[0].NoProgress
		default:
			t.Fatal("no service ran")

			return false
		}
	}

	commands := [][]string{
		{"backup", "-b", "backup.zip"},
		{"decrypt", "-b", "backup.zip.enc"},
		{"encrypt", "-b", "backup.zip"},
		{"restore", "-b", "backup.zip"},
	}

	tests := []struct {
		name   string
		before []string
		after  []string
		env    string
		want   bool
	}{
		{name: "default", want: false},
		{name: "flag after the command", after: []string{"--no-progress"}, want: true},
		{name: "flag before the command", before: []string{"--no-progress"}, want: true},
		{name: "environment variable", env: "true", want: true},
		{name: "flag wins over the environment variable", after: []string{"--no-progress=false"}, env: "true", want: false},
	}

	for _, command := range commands {
		for _, tt := range tests {
			t.Run(command[0]+"/"+tt.name, func(t *testing.T) {
				if tt.env != "" {
					t.Setenv("MACOS_INSTALL_NO_PROGRESS", tt.env)
				}

				rec := &recorder{}
				args := slices.Concat(tt.before, command, tt.after)

				if _, err := execute(t, rec, args...); err != nil {
					t.Fatalf("execute returned an error: %v", err)
				}

				if got := noProgress(t, rec); got != tt.want {
					t.Errorf("NoProgress = %t, want %t", got, tt.want)
				}
			})
		}
	}
}

func TestRestore_PassesFlagsToTheService(t *testing.T) {
	rec := &recorder{}

	_, err := execute(t, rec, "restore", "--backup-file", "backup.zip.enc", "--password", "secret", "--dry-run=false")
	if err != nil {
		t.Fatalf("execute returned an error: %v", err)
	}

	want := restore.Options{BackupFile: "backup.zip.enc", DryRun: false, Password: "secret"}
	if len(rec.restore) != 1 || rec.restore[0] != want {
		t.Errorf("restore options = %+v, want %+v", rec.restore, want)
	}
}

func TestEncrypt_PassesFlagsToTheService(t *testing.T) {
	rec := &recorder{}

	if _, err := execute(t, rec, "encrypt", "-b", "backup.zip", "-p", "secret"); err != nil {
		t.Fatalf("execute returned an error: %v", err)
	}

	want := encrypt.Options{BackupFile: "backup.zip", Password: "secret"}
	if len(rec.encrypt) != 1 || rec.encrypt[0] != want {
		t.Errorf("encrypt options = %+v, want %+v", rec.encrypt, want)
	}
}

func TestDecrypt_PassesFlagsToTheService(t *testing.T) {
	rec := &recorder{}

	if _, err := execute(t, rec, "decrypt", "-b", "backup.zip.enc", "-p", "secret"); err != nil {
		t.Fatalf("execute returned an error: %v", err)
	}

	want := decrypt.Options{BackupFile: "backup.zip.enc", Password: "secret"}
	if len(rec.decrypt) != 1 || rec.decrypt[0] != want {
		t.Errorf("decrypt options = %+v, want %+v", rec.decrypt, want)
	}
}

func TestPrintBackupLocations_Format(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "default", args: []string{"print-backup-locations"}, want: constants.DefaultTableFormat},
		{name: "short flag", args: []string{"print-backup-locations", "-f", "csv"}, want: "csv"},
		{name: "long flag", args: []string{"print-backup-locations", "--format", "markdown"}, want: "markdown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := &recorder{}

			if _, err := execute(t, rec, tt.args...); err != nil {
				t.Fatalf("execute returned an error: %v", err)
			}

			want := locations.Options{Format: tt.want}
			if len(rec.locations) != 1 || rec.locations[0] != want {
				t.Errorf("locations options = %+v, want %+v", rec.locations, want)
			}
		})
	}
}

func TestPrintBackupLocations_CompletesFormats(t *testing.T) {
	out, err := execute(t, &recorder{}, "__complete", "print-backup-locations", "--format", "co")
	if err != nil {
		t.Fatalf("execute returned an error: %v", err)
	}

	for _, want := range []string{"colored-bright", "colored-dark"} {
		if !strings.Contains(out, want) {
			t.Errorf("completions are missing %q:\n%s", want, out)
		}
	}

	if strings.Contains(out, "markdown") {
		t.Errorf("completions include a format that does not match the prefix:\n%s", out)
	}
}

func TestEnvironment_SetsFlags(t *testing.T) {
	t.Setenv("MACOS_INSTALL_BACKUP_FILE", "from-env.zip")
	t.Setenv("MACOS_INSTALL_PASSWORD", "env-secret")
	t.Setenv("MACOS_INSTALL_EXTRA_LOCATION", "/opt/one"+string(filepath.ListSeparator)+"/opt/two")

	rec := &recorder{}

	// The backup file is a required flag, which the environment variable satisfies.
	if _, err := execute(t, rec, "backup"); err != nil {
		t.Fatalf("execute returned an error: %v", err)
	}

	got := rec.backup[0]

	if got.BackupFile != "from-env.zip" || got.Password != "env-secret" {
		t.Errorf("backup options = %+v, want the values from the environment", got)
	}

	if want := []string{"/opt/one", "/opt/two"}; !slices.Equal(got.ExtraLocations, want) {
		t.Errorf("ExtraLocations = %v, want %v", got.ExtraLocations, want)
	}
}

func TestEnvironment_FlagWinsOverVariable(t *testing.T) {
	t.Setenv("MACOS_INSTALL_BACKUP_FILE", "from-env.zip")
	t.Setenv("MACOS_INSTALL_FORMAT", "csv")

	rec := &recorder{}

	if _, err := execute(t, rec, "restore", "-b", "from-flag.zip"); err != nil {
		t.Fatalf("execute returned an error: %v", err)
	}

	if got := rec.restore[0].BackupFile; got != "from-flag.zip" {
		t.Errorf("BackupFile = %q, want the value of the flag", got)
	}

	if _, err := execute(t, rec, "print-backup-locations"); err != nil {
		t.Fatalf("execute returned an error: %v", err)
	}

	if got := rec.locations[0].Format; got != "csv" {
		t.Errorf("Format = %q, want the value from the environment", got)
	}
}

func TestEnvironment_InvalidValue(t *testing.T) {
	t.Setenv("MACOS_INSTALL_DRY_RUN", "maybe")

	rec := &recorder{}

	_, err := execute(t, rec, "backup", "-b", "backup.zip")
	if err == nil {
		t.Fatal("execute returned no error for an invalid environment variable")
	}

	if !strings.Contains(err.Error(), "MACOS_INSTALL_DRY_RUN") {
		t.Errorf("error %q does not name the environment variable", err)
	}

	if len(rec.backup) != 0 {
		t.Error("the backup service ran despite the invalid environment variable")
	}
}

func TestCommands_RejectInvalidInvocations(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "backup without a backup file", args: []string{"backup"}},
		{name: "restore without a backup file", args: []string{"restore"}},
		{name: "encrypt without a backup file", args: []string{"encrypt"}},
		{name: "decrypt without a backup file", args: []string{"decrypt"}},
		{name: "backup with an argument", args: []string{"backup", "-b", "backup.zip", "extra"}},
		{name: "version with an argument", args: []string{"version", "extra"}},
		{name: "unknown flag", args: []string{"print-backup-locations", "--colour"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := &recorder{}

			if _, err := execute(t, rec, tt.args...); err == nil {
				t.Error("execute returned no error")
			}

			if len(rec.backup)+len(rec.restore)+len(rec.encrypt)+len(rec.decrypt)+len(rec.locations) != 0 {
				t.Error("a service ran despite the invalid invocation")
			}
		})
	}
}

func TestCommands_ReturnServiceErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "backup", args: []string{"backup", "-b", "backup.zip"}},
		{name: "restore", args: []string{"restore", "-b", "backup.zip"}},
		{name: "encrypt", args: []string{"encrypt", "-b", "backup.zip"}},
		{name: "decrypt", args: []string{"decrypt", "-b", "backup.zip.enc"}},
		{name: "print-backup-locations", args: []string{"print-backup-locations"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := &recorder{err: errRunner}

			if _, err := execute(t, rec, tt.args...); !errors.Is(err, errRunner) {
				t.Errorf("execute error = %v, want %v", err, errRunner)
			}
		})
	}
}

func TestGetRootCmd_HasEveryCommand(t *testing.T) {
	root := GetRootCmd()

	if root.Name() != constants.ApplicationName {
		t.Errorf("root command is named %q, want %q", root.Name(), constants.ApplicationName)
	}

	var names []string
	for _, command := range root.Commands() {
		names = append(names, command.Name())
	}

	want := []string{"backup", "decrypt", "encrypt", "print-backup-locations", "restore", "version"}
	if !slices.Equal(names, want) {
		t.Errorf("commands = %v, want %v", names, want)
	}
}
