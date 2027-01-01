# Proposal: lyrics-offset-bulk-cli

## Why

The CLI can set a lyrics offset for one track (`--lyrics-offset`) or for every
track matching a search query (`--lyrics-offset-search`), and clear every
offset at once (`--clear-lyrics-offsets`). Two common bulk edits are still
missing: applying one offset to every track of a playlist, and deleting the
saved offset for a subset of tracks (query matches or a playlist) without
wiping the rest.

## What Changes

- `--lyrics-offset-playlist <名称>` combined with `--offset-ms <毫秒>`: set
  the clamped (±30000) offset for every library track of the named playlist
  (Favorites accepted case-insensitively), sharing the summary output format
  of `--lyrics-offset-search`.
- `--remove-lyrics-offset-search <查询>` (repeatable) and
  `--remove-lyrics-offset-playlist <名称>` (repeatable): delete the stored
  `lyrics_offset.*` setting for matching library tracks (union, duplicates
  ignored), leaving other offsets untouched. Prints
  `Removed N lyrics offsets` / `Would remove N lyrics offsets` counting only
  tracks that actually had a stored offset.
- All new flags are one-shot modes mutually exclusive with the other modes
  and with each other as appropriate; validation errors exit 2.
