Restore the contents of a backup file, then write the Git and SSH configuration for the current user.

Every file in the backup is verified against the checksum that was recorded when the backup was made, and nothing is
restored when a file does not match. Each backed up location is then moved into place. A file or directory that already
exists there is kept as a copy whose name ends in the current date, such as `~/.ssh_2026-01-31`.

After the locations are restored:

- `~/.gitconfig` is written, pointing at the `gpg` and `sops` programs found on this machine
- `~/.ssh/config` is written, and the permissions of the SSH directory and its private keys are tightened

When the backup is encrypted and `--password` is omitted, the password is asked for.

By default this command only lists what it would restore. It still opens and verifies the backup to do so, which means
that an encrypted backup needs its password. Pass `--dry-run=false` to restore the backup.
