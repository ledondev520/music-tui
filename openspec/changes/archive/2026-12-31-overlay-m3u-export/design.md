## Context

Playlist list `w` (`playlist.export_m3u`) calls `cmdExportPlaylist`, which writes via `library.WriteM3U` to `exportPlaylistPath(name)` and returns `playlistExportedMsg{path, err}` handled in `update.go` with `playlist_exported` / `playlist_export_error` status strings.

## Decisions

- Add a shared `cmdExportTracks(name string, tracks []library.Track) tea.Cmd` in `actions_playlist.go` that reuses `exportPlaylistPath` and `library.WriteM3U` and returns `playlistExportedMsg`.
- Queue export collects `a.ids` in order, skipping IDs absent from the library (`findTrackByID`), and uses `T("queue_playlist_default")` as the file name.
- Recent export uses `a.recentTracks` (display order after sort) with `T("recent_title")` as the file name.
- Top-played export uses `a.tpEntries` tracks (display order after sort) with `T("top_played_title")` as the file name.
- Bindings are `w` in `scopeOverlayQueue`, `scopeOverlayRecent` and `scopeOverlayTopPlayed`, reusing `hint_playlist_export` as the short label and new `action_queue_export` / `action_replay_export` / `action_top_played_export` descriptions in both languages.
