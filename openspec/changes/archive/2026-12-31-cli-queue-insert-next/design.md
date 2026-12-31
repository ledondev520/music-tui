# Design
- `prependQueueIDs(st, ids) (int, error)`: resolves fresh IDs (not already in queue_ids, deduped in order), prepends them before the existing queue preserving existing order, saves once. Used by both new run functions.
- `runQueueNext(st, paths, dryRun, stdout, stderr)` mirrors `runQueueTracks` path validation, then previews or prepends. `runImportQueueNext(st, path, dryRun, stdout, stderr)` mirrors `runImportQueue` (unknown paths skipped), then same.
- `--absolute` unaffected; both enter dry-run support set, modeCount, conflict cases (rename in error message per flag), help under Play queue, README.
