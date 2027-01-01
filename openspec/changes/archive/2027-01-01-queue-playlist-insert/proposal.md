# Proposal: queue-playlist-insert

## Why

`--queue-playlist` appends a playlist to the queue end and
`--queue-playlist-next` prepends its unqueued tracks, while `--queue-insert`
/ `--queue-insert-search` insert explicit tracks or query matches at an index.
There is no way to insert a whole playlist (or its query-filtered, sorted,
limited subset) at an arbitrary queue position in one command.

## What Changes

- Add one-shot `--queue-playlist-insert <name>` paired with `--to-index <n>`:
  loads the playlist tracks, applies `--query`, `--sort-by` and `--limit`,
  skips IDs already queued, and inserts the remaining tracks in playlist order
  at the zero-based queue index (clamped to `[0, queue length]`), keeping
  dangling entries and other entries' relative order.  Prints
  `Inserted N tracks into the queue at position <n+1>` (dry-run
  `Would insert ...`).
- Extract the shared playlist-to-queue preparation from
  `runQueueFromPlaylist` so all three queue-playlist flags share playlist
  lookup, filtering, sorting and limiting.
- `--to-index` now also accepts `--queue-playlist-insert`; `--query`,
  `--sort-by`, `--limit` and `--dry-run` allow lists include it; conflicts
  with other one-shot modes exit 2.
