## Why

`--dry-run` covers most write modes but not the remaining ones: `--sync`, `--export-backup` and `--import-backup`. Users previewing a sync or a backup restore still have to commit the change to find out what it would do.

## What Changes

- `--sync --dry-run` walks the music directory and compares against stored mtimes without parsing or writing: prints `Would sync: A added, U updated, R removed` and exits 0.
- `--export-backup <path> --dry-run` validates the destination is free and prints `Would back up database to <path>`.
- `--import-backup <path> --dry-run` validates the backup file and prints `Would restore database from <path> (N tracks)` without replacing the database.
