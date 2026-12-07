# macos-installation

`macos-install` backs up the files that make up a macOS development environment, and restores them on a new machine.

A backup is a single file that holds your shell, Git, SSH, GPG and other configuration. It can be encrypted with a
password, and every file in it is recorded with a checksum that is verified when the backup is restored.

## Table of Contents

- [Install](#install)
- [Usage](#usage)
  - [Dry runs](#dry-runs)
  - [Backup](#backup)
  - [Restore](#restore)
  - [Encrypt and decrypt](#encrypt-and-decrypt)
  - [Progress](#progress)
  - [Environment variables](#environment-variables)
- [Backup file format](#backup-file-format)
- [Development](#development)

## Install

### From a release

Download the archive for your platform from the
[releases page](https://github.com/sc250024/macos-installation/releases), and move the `macos-install` binary in it to
a directory on your `PATH`. The archive also holds shell completions and the command reference.

### From source

Building from source needs Go 1.27 or later.

```console
$ git clone https://github.com/sc250024/macos-installation.git
$ cd macos-installation

# Build bin/macos-install
$ make build

# Or build it and move it to $(brew --prefix)/bin
$ make build-and-move
```

### Shell completion

```console
$ macos-install completion zsh > "$(brew --prefix)/share/zsh/site-functions/_macos-install"
```

Run `macos-install completion --help` for the other shells.

## Usage

Every command is described in the [command reference](docs/macos-install/README.md), and by `--help`.

| Command                  | What it does                                                           |
| ------------------------ | ---------------------------------------------------------------------- |
| `backup`                 | Back up the default locations, and any extra ones, into a single file  |
| `restore`                | Restore a backup file, then write the Git and SSH configuration        |
| `encrypt`                | Encrypt an unencrypted backup file                                     |
| `decrypt`                | Decrypt an encrypted backup file                                       |
| `print-backup-locations` | Print the locations that every backup includes                         |
| `version`                | Print the version information                                          |

### Dry runs

`backup` and `restore` only describe what they would do, until they are run with `--dry-run=false`:

```console
$ macos-install backup --backup-file backup.zip
[DRY-RUN] Creating backup file 'backup.zip' of the following locations:
- /Users/<user>/.gitconfig
- /Users/<user>/.ssh
...
```

`encrypt` and `decrypt` only ever write a copy next to the file they are given, so they ignore `--dry-run`.

### Backup

See which locations every backup includes, and which of them exist on this machine:

```console
$ macos-install print-backup-locations
==> Printing backup files / folders for user '<user>'
+--------------------------------+-----------+--------+
| LOCATION                       | PATH TYPE | EXISTS |
+--------------------------------+-----------+--------+
| /Users/<user>/.git-template    | N/A       | ❌     |
| /Users/<user>/.gitconfig       | File      | ✅     |
...
```

The table can be drawn in other styles with `--format`, including `markdown` and `csv`.

Create a backup:

```console
# Encrypted: writes backup.zip.enc
$ macos-install backup --backup-file backup.zip --password '<password>' --dry-run=false

# Add files or directories to the default locations
$ macos-install backup --backup-file backup.zip --extra-location ~/notes --extra-location /opt/tools --dry-run=false
```

When `--password` is omitted on a terminal, the password is asked for twice. Leaving it empty creates an unencrypted
backup. The backup file is only readable by you, because it holds your SSH and GPG keys.

A default location that does not exist is skipped. An extra location has to exist.

### Restore

Restoring a new machine takes two steps.

#### Step 1: Homebrew

Install everything in the `Brewfile`:

```console
$ brew bundle --file brew/Brewfile --verbose
```

`make update-brewfile` rewrites the `Brewfile` from the packages installed on the current machine.

#### Step 2: Restore the backup

```console
# See what would be restored
$ macos-install restore --backup-file backup.zip.enc

# Restore it
$ macos-install restore --backup-file backup.zip.enc --dry-run=false
```

A restore:

1. Verifies every file in the backup against its checksum, and stops before changing anything when one does not match.
2. Moves each backed up location into place. A file or directory that already exists there is kept as a copy whose name
   ends in the current date, such as `~/.ssh_2026-01-31`.
3. Writes `~/.gitconfig`, pointing at the `gpg` and `sops` programs found on this machine.
4. Writes `~/.ssh/config`, and restricts the SSH directory and its keys to their owner.

When the backup is encrypted and `--password` is omitted on a terminal, the password is asked for. A dry run also opens
and verifies the backup, so it needs the password as well.

### Encrypt and decrypt

```console
# Writes backup.zip.enc, and leaves backup.zip in place
$ macos-install encrypt --backup-file backup.zip

# Writes backup.zip, and leaves backup.zip.enc in place
$ macos-install decrypt --backup-file backup.zip.enc
```

### Progress

`backup`, `restore`, `encrypt` and `decrypt` show how far along they are, with one line for each phase of the work:

```console
$ macos-install backup --backup-file backup.zip --extra-location ~/projects --dry-run=false
...
Scanning      done [0s]
Deriving key  done [320ms]
Archiving      14% [##................] [218.17MB in 300ms; ~ETA: 2s; 722.20MB/s]
```

| Command   | Phases                                                           |
| --------- | ---------------------------------------------------------------- |
| `backup`  | Scanning, Deriving key (with a password), Archiving              |
| `restore` | Deriving key (for an encrypted backup), Extracting, Verifying    |
| `encrypt` | Deriving key, Encrypting                                         |
| `decrypt` | Deriving key, Decrypting                                         |

The lines are drawn on standard error, and only when that is a terminal. In a script, a pipeline or a CI job nothing is
drawn, and the output is what it would be without them. Pass `--no-progress` to switch them off on a terminal as well.

Pressing Ctrl-C while one of these commands is working stops it, and removes the file it was writing: a backup file is
either complete or not there at all. A restore that is interrupted before it has verified the backup changes nothing.
One that is interrupted while it moves the locations into place finishes the location it is working on, leaves the ones
it has already restored where they are, and stops. Pressing Ctrl-C a second time ends a command on the spot.

### Environment variables

Every flag can also be set through an environment variable. A flag given on the command line takes precedence over its
environment variable.

| Flag               | Environment variable           | Notes                                              |
| ------------------ | ------------------------------ | -------------------------------------------------- |
| `--backup-file`    | `MACOS_INSTALL_BACKUP_FILE`    |                                                    |
| `--debug`          | `MACOS_INSTALL_DEBUG`          |                                                    |
| `--dry-run`        | `MACOS_INSTALL_DRY_RUN`        | Defaults to `true`                                 |
| `--extra-location` | `MACOS_INSTALL_EXTRA_LOCATION` | Several locations are separated by `:`, as in PATH |
| `--format`         | `MACOS_INSTALL_FORMAT`         |                                                    |
| `--no-progress`    | `MACOS_INSTALL_NO_PROGRESS`    | Progress is only ever drawn on a terminal          |
| `--password`       | `MACOS_INSTALL_PASSWORD`       | Keeps the password out of your shell history       |

## Backup file format

A backup is a ZIP archive:

| Entry           | Contents                                                                         |
| --------------- | -------------------------------------------------------------------------------- |
| `home/`         | Locations inside your home directory, stored relative to it                      |
| `root/`         | Extra locations outside your home directory, stored under their absolute path    |
| `manifest.json` | When and where the backup was made, its locations, and a checksum of every file  |

Locations inside the home directory are stored relative to it, so a backup can be restored for a user whose home
directory is somewhere else.

An encrypted backup is that archive, encrypted with a password using [age](https://age-encryption.org). Its name ends
in `.enc`, and it can also be decrypted with the `age` command line tool.

Backups made by the Python version of this tool use a different format, and cannot be restored by this version.

## Development

```console
$ make help
```

| Target                     | What it does                                                    |
| -------------------------- | --------------------------------------------------------------- |
| `make build`               | Build `bin/macos-install`                                       |
| `make gotestsum`           | Run the unit tests                                              |
| `make test-integration`    | Run the end-to-end tests against a freshly built binary         |
| `make golangci-lint`       | Lint the code for macOS and Linux                               |
| `make docs`                | Regenerate the command reference in `docs/macos-install`        |
| `make goreleaser-snapshot` | Build the release archives locally, without publishing anything |

The code is laid out as follows:

| Path                          | Contents                                                                           |
| ----------------------------- | ---------------------------------------------------------------------------------- |
| `main.go`                     | Calls `cmd.Execute`                                                                |
| `cmd/macos-install/cmd`       | The command line: flags, environment variables and help texts, and nothing else    |
| `cmd/gen-docs`                | Generates the command reference                                                    |
| `internal/command/<command>`  | What each command does, as a `Service` whose dependencies are injected             |
| `internal/constants`          | Constants and variables that are used throughout                                   |
| `internal/`                   | Everything else: archives, encryption, the manifest, templates, prompts, and files |
| `tests/integration`           | End-to-end tests, which run the binary against a temporary home directory          |

The end-to-end tests never read or change your own home directory.
