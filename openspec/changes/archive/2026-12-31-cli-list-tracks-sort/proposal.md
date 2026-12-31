# Sort --list-tracks output with --sort-by

## Why
`--sort-by` is shared by `--sort-playlist` and `--sort-queue`, but the full-library listing added in round 468 always prints library default order. Users exporting or scripting a library view often want the same field ordering the TUI offers, consistent with `--sort-playlist`.

## What Changes
- `--list-tracks` and `--list-tracks-json` now accept `--sort-by <field>` (`artist_album`, `title`, `album`, `year`, `duration`, `format`, `added`), sorting the whole library with the shared `library.SortTracks` semantics before printing (text rows / `<N> tracks` / JSON array / M3U export).
- `--sort-by` validation now allows the new pairing; `--sort-by` without a supported mode still exits 2.
