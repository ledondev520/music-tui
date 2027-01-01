# Proposal: playlist-remove-missing

## Why

`--prune-missing` deletes library tracks whose files vanished (and cleans
references everywhere), and the TUI queue has `X` to drop missing entries,
but there is no way to drop dangling playlist rows (tracks removed from the
library while playlist rows linger) from one or all playlists without
deleting real library entries.

## What Changes

- Add `--prune-playlist-missing [<name>]`?  Keep it simple: add
  `--remove-missing-from-playlist <name>` which deletes every playlist row
  whose track ID no longer exists in the library and prints
  `Removed N missing tracks from <name>` (dry-run
  `Would remove N missing tracks from <name>`); unknown playlist exits 1.
- Add `--remove-missing-from-all-playlists` which applies the same cleanup to
  every non-Favorites playlist and prints the per-playlist rows plus a total
  `Removed N missing tracks from M playlists`.
- Both support `--dry-run`, conflict with other one-shot modes (exit 2) and
  are listed in `--help`.

## Design

- `store/playlist.go`: `RemoveMissingTracksFromPlaylist(playlistID string)
  (int, error)` deletes `playlist_tracks` rows whose `track_id` is absent from
  `tracks`, returning the removed count; `CountMissingTracksInPlaylist`?  The
  dry-run can count in Go by comparing `GetPlaylistTracks` (inner join already
  hides missing rows) against `SELECT track_id FROM playlist_tracks`; add
  `MissingTrackCount(playlistID string) (int, error)` to the store.
- `cli_playlist.go`: `runRemoveMissingFromPlaylist(st, name, dryRun, stdout,
  stderr)` and `runRemoveMissingFromAllPlaylists(st, dryRun, stdout, stderr)`.
- `cli_args.go`/`main.go`: flags, validation, help, dry-run allow list,
  modeCount, conflicts, dispatch.  README row and CHANGELOG bullet; tests in
  `cmd/music-tui/main_playlist_missing_test.go` and
  `internal/store/playlist_missing_test.go`.
