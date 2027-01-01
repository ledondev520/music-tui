# Design: remove-history-playlist-cli

- `cmd/music-tui/cli_history.go`: extend
  `runRemoveHistory(st, paths, queries, playlists []string, dryRun, ...)`,
  `runRemoveStats(...)` and `runRemovePlayLog(...)` with a `playlists`
  parameter; add `trackIDsForPlaylists(st, names, stderr) (map[string]struct{}, bool)`
  resolving each name with `lookupPlaylistForCLI` and `st.GetPlaylistTracks`,
  merging into the existing `drop`/`seen`/`qIDs` ID set.
- Update existing test call sites (mechanical: insert `nil` for playlists).
- `cmd/music-tui/cli_args.go`:
  - fields `historyRemovePlaylist`, `statsRemovePlaylist`,
    `playLogRemovePlaylist []string`;
  - flags `--remove-history-playlist`, `--remove-stats-playlist`,
    `--remove-play-log-playlist` (repeatable `stringListFlag`);
  - validation via a `checkRequiredPlaylists` helper mirroring
    `checkRequiredQueries`; `modeCount` slots for the three `Remove` groups
    already combine `(historyRemoveSet || historyRemoveSearchSet)` etc., add
    the playlist sets; conflict switch entries; dry-run allow-list entries.
  - `main.go` dispatch passes the playlist slices.
- README rows in 历史与统计; `main_test.go` flags slice.
- Tests: `cmd/music-tui/main_remove_playlist_test.go`.
