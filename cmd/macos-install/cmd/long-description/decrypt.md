Decrypt an encrypted backup file.

The decrypted copy is written next to the backup file, under the same name without `.enc`. The backup file itself is
left in place. When `--password` is omitted the password is asked for.

This command only ever writes the decrypted copy, so it ignores `--dry-run`.
