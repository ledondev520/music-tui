# Proposal: queue-heal-order

## Why

`--queue-prune` removes dangling queue IDs, and `--dedupe-queue` removes
duplicates, but a user wanting to move queued tracks that are not in the
library to the end (keeping their relative order) has no option.  Long-lived
queues accumulate missing entries interleaved with playable ones.

## What Changes

- Add `--queue-missing-last` one-shot mode: reorders the persisted queue so
  entries still in the library come first and dangling (missing) IDs move to
  the end, each group keeping its relative order.  Prints
  `Moved N missing entries to the end of the queue` (dry-run
  `Would move N missing entries to the end of the queue`); exits 0 when there
  are no missing entries.
- Supports `--dry-run`; conflicts with other one-shot modes exit 2; help
  output lists the flag.

## Design

- `cli_queue.go`: `runQueueMissingLast(st, dryRun, stdout, stderr) int`
  reads `KeyQueueIDs`, computes the set of library IDs (`st.AllTracks()`),
  partitions the queue IDs into present and missing slices preserving order,
  saves the concatenation when different, and prints the count of moved
  missing entries.
- `cli_args.go`: bool flag `queueMissingLast`; add to `--dry-run` allow list,
  `modeCount`, conflict switch case, help line and cliArgs return.
- `main.go` dispatch next to `queuePrune`.
- README command-line table row and CHANGELOG bullet; tests in
  `cmd/music-tui/main_queue_missing_last_test.go`.
