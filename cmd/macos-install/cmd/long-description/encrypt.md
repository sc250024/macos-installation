Encrypt an unencrypted backup file with a password.

The encrypted copy is written next to the backup file, under the same name followed by `.enc`. The backup file itself
is left in place. When `--password` is omitted the password is asked for twice, to catch a typing mistake.

This command only ever writes the encrypted copy, so it ignores `--dry-run`.
