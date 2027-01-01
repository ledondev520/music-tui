# Proposal: playlist-missing-rows

## Why

Deleting tracks from the library (or pruning missing files) leaves dangling
rows in playlist_tracks.  The CLI can already remove them
(`--remove-missing-from-playlist` / `--remove-missing-from-all-playlists`),
but the TUI playlist list neither shows that a playlist carries orphaned
rows nor lets the user clean them up, and `--list-playlists-json` omits the
count.

## What Changes

- Store: `Playlist.MissingCount` is populated by `GetPlaylists` (number of
  playlist_tracks rows whose track ID no longer exists in the library).
- TUI playlist list: rows with missing rows show a localized ` · N missing`
  (` · N 缺失`) suffix after the track count / duration column; `X` in the
  playlist list scope prunes that playlist's dangling rows (new action
  `playlist.remove_missing`), refreshing counts and showing a localized
  status (`Removed N missing tracks from <name>` or `No missing tracks`),
  with no effect on the live track order.
- CLI: `--list-playlists-json` gains an additive `missing` integer field.
- Regenerate golden help/README key tables; update CHANGELOG; tests for
  store count, TUI suffix and prune action, CLI JSON field.
