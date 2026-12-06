Back up the default locations, and any extra ones, into a single backup file.

The default locations are the files and directories listed by the `print-backup-locations` command. A default location
that does not exist is skipped. An extra location, added with `--extra-location`, has to exist. Locations inside your
home directory are stored relative to it, so that a backup can be restored for a user with a different home directory.

The backup is encrypted when a password is given, and the name of the backup file then ends in `.enc`. When
`--password` is omitted the password is asked for, provided there is a terminal to ask on. Leaving it empty, or having
no terminal, creates an unencrypted backup.

By default this command only lists the locations it would back up. Pass `--dry-run=false` to create the backup file.
