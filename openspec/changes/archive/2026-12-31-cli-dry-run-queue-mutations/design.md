# Design
- Add `dryRun bool` to `runQueueTracks`, `runImportQueue`, `runSearchTracks` (queue branch only) and `runQueueRemove`? (queue-remove already supports dry-run). Missing: `--queue`, `--import-queue`, `--search-queue`.
- `runQueueTracks(st, paths, dryRun, stdout, stderr)`: after resolving IDs and computing added count, if dryRun prints `Would queue N tracks` without writing (same wording as `--queue-next --dry-run`).
- `runImportQueue(st, path, dryRun, stdout, stderr)` and `runImportQueueNext` share `freshQueueIDs`; print `Would queue N tracks` when dry-run.
- `runSearchTracks(st, query, queue, dryRun, stdout, stderr)`: in queue mode dry-run previews `Would queue N tracks` without saving; print mode ignores dry-run (but validation rejects --dry-run with --search since --search is not a write mode).
- cliArgs.go dry-run support set adds `queuePaths > 0`, `importQueueSet`, `searchQueueSet`; help `--dry-run` line remains generic.
