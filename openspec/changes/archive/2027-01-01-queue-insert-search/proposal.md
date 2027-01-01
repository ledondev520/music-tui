# Proposal: queue-insert-search

## Why

`--queue-insert` inserts explicit file paths at a queue index, and
`--playlist-insert-search` inserts query matches at a playlist position, but
there is no way to insert the tracks matching a shared search query into the
saved play queue at a chosen index in one command.

## What Changes

- Add repeatable `--queue-insert-search <query>` paired with `--to-index <n>`:
  matches the library with the shared search syntax (same as `--search`, with
  `-` exclusion, field prefixes and quoted phrases), optionally sorts with
  `--sort-by` and truncates with `--limit`, then inserts the de-duplicated
  matches that are not already queued at the zero-based queue index, clamping
  out-of-range indices to the queue end.
- Extract the shared queue insertion loop so `--queue-insert` and
  `--queue-insert-search` share skip-existing, status text and dry-run
  behaviour.
- `--to-index` now requires `--queue-move`, `--queue-insert` or
  `--queue-insert-search`; `--queue-insert-search` conflicts with
  `--queue-move`, `--queue-insert` and other one-shot modes.
