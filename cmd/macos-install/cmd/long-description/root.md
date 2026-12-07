macos-install backs up the files that make up a macOS development environment, and restores them on a new machine.

A backup is a single file that holds your shell, Git, SSH, GPG and other configuration. It can be encrypted with a
password, and every file in it is recorded with a checksum that is verified when the backup is restored.

Features:

- Back up a fixed set of default locations, plus any extra files or directories
- Encrypt and decrypt backup files with a password
- Restore a backup, keeping a dated copy of everything it replaces
- Write the Git and SSH configuration for the current user after a restore

Commands that change your files only describe what they would do, until they are run with `--dry-run=false`.

Commands that read or write a backup file show their progress on standard error while they work, when that is a
terminal. Pass `--no-progress` to switch that off. Interrupting one of them with Ctrl-C removes the file it was
writing, so that a backup file is either complete or not there at all.

Every flag can also be set through an environment variable named after it, such as `MACOS_INSTALL_BACKUP_FILE` for
`--backup-file`. A flag given on the command line takes precedence over its environment variable.
