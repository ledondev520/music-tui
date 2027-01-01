# Design: queue-insert-search

- `cliArgs.queueInsertSearch []string` holds the repeatable flag values.
- `cmd/music-tui/cli_queue.go`: split `runQueueInsertAt` into
  `insertQueueIDs(st, ids, index, dryRun, stdout, stderr)` and keep
  `runQueueInsertAt` as the path resolver. Add `runQueueInsertSearch(st, queries,
  sortBy string, limit, index int, dryRun bool, stdout, stderr io.Writer)` which
  unions `matchLibraryTracks` results in query order, sorts by `sortBy`, applies
  `limit`, then calls the shared helper.
- Validation in `cli_args.go`: each query must be non-empty; `--to-index` is
  required and must not be negative; conflicts exit 2 with readable messages on
  stderr; `--query`/`--sort-by`/`--limit`/`--dry-run` allow lists and
  `modeCount` include the new flag.
- Output matches `--queue-insert`: `Inserted N tracks into the queue at
  position M` (or `Would insert ...` with `--dry-run`), positions are 1-based in
  the message while the input index is 0-based.
- README command-line table and CHANGELOG get a new row/bullet.
