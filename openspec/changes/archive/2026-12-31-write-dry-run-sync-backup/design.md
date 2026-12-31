## Context

`--dry-run` is accepted for write modes and export modes (round 496). `--sync` walks the directory and upserts/prunes tracks via `store.SyncDir`; `--export-backup` calls `Store.VacuumInto`; `--import-backup` runs before opening the store and calls `store.CheckBackupFile` + `store.ReplaceDatabase`.

## Decisions

- `store.PreviewSyncDir(ctx, dir, s)` reuses the same walk and mtime comparison rules as `SyncDir` but never parses audio or touches the database. It returns added (new paths), updated (mtime changed), removed (stored paths missing from the walk, only when the walk completed), and the first non-fatal error. Invalid root directory returns an error.
- `runSync` gains a `dryRun` parameter. With dry-run it calls `PreviewSyncDir` and prints the `Would sync: ...` summary; sync warnings still go to stderr.
- `runExportBackup` gains `dryRun`: it rejects an empty destination or an existing file (same as the real mode) and prints the preview without creating directories or files.
- `runImportBackup` gains `dryRun`: it still validates the backup (exit 1 + readable error when invalid) and prints the preview without replacing the database.
- `--sync-json` is unchanged (no dry-run pairing).
