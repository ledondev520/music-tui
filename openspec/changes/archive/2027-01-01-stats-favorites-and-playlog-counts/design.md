## Context

`runStats` and `runStatsJSON` in `cmd/music-tui/cli_stats.go` gather counts from `st.AllTracks`, `st.GetPlaylists` and `st.HistoryCount`.

## Decisions

- `favorites, err := st.PlaylistTrackCount(store.FavoritesPlaylistID)` (the favorites playlist is included in the existing `Playlists` exclusion count; the new counter reports live track membership). On error print `music-tui: stats: %v` and return 1 like the other lookups.
- `playLog, err := st.PlayLogCount()`.
- Text lines appended after `Play history entries: %d`: `Favorites: %d`, `Play log entries: %d`.
- JSON struct fields `Favorites int `json:"favorites"`` and `PlayLogEntries int `json:"play_log_entries"`` set in `runStatsJSON`.

## Risks

- Existing CLI tests that compare the full `--stats` text or decode `statsJSONResult` must be updated for the new lines/fields.
