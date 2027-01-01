# Proposal: lyrics-offset-search

## Why

`--lyrics-offset <path> --offset-ms <ms>` sets a saved lyrics offset for one
track at a time.  After discovering a consistent offset problem across an
album or artist (e.g. every track from one release), users need to apply the
same offset to a whole matching set in one command.

## What Changes

- Add one-shot `--lyrics-offset-search <query>` paired with `--offset-ms <ms>`:
  matches library tracks with the shared search syntax (field prefixes,
  quoted phrases, `-` exclusion) and saves the clamped (±30000 ms) offset for
  every match, printing `Set lyrics offset for N tracks to +0.5s`; with
  `--dry-run` prints `Would set lyrics offset for N tracks to +0.5s` and
  writes nothing; blank query, missing `--offset-ms` or conflicts with other
  one-shot modes exit 2.
- `--offset-ms` now also requires `--lyrics-offset` or `--lyrics-offset-search`.
- Help output, README command-line table and CHANGELOG updated; tests in
  `cmd/music-tui/main_lyrics_offset_search_test.go`.
