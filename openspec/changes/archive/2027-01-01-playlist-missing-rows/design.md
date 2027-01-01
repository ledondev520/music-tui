# Design: playlist-missing-rows

- `internal/store/playlist.go`: add `MissingCount int` to `Playlist`; extend
  `GetPlaylists` SELECT with
  `COALESCE(SUM(CASE WHEN pt.track_id IS NOT NULL AND t.id IS NULL THEN 1 ELSE 0 END), 0)`.
  `MissingTrackCount` remains for single-playlist lookups.
- `internal/tui/render_tab_playlist.go`: `playlistListMissingSuffix(pl)` returns
  `" · " + fmt.Sprintf(T("playlist_missing_suffix"), pl.MissingCount)` when > 0; append it in the
  row right column and include its width in `refreshPlListMaxColW`.
- `internal/tui/keymap.go`: add `actionPlaylistListRemoveMissing ActionID = "playlist.remove_missing"`,
  binding `b(actionPlaylistListRemoveMissing, []string{"X"}, "X", "X", "hint_playlist_remove_missing", "action_playlist_remove_missing", groupObject, 42, allScopes(scopePlaylistList))`.
  i18n keys: `hint_playlist_remove_missing` ("Prune missing"/"清理缺失"), `action_playlist_remove_missing`
  ("Remove missing tracks from the playlist"/"移除歌单中的缺失曲目"),
  `playlist_missing_suffix` ("%d missing"/"%d 缺失"),
  `playlist_missing_removed` ("Removed %d missing tracks from %s"/"已从 %s 移除 %d 条缺失曲目"),
  `playlist_no_missing` ("No missing tracks"/"没有缺失曲目").
- `internal/tui/actions_playlist.go`: `cmdRemoveMissingFromPlaylist(id, name)` calls
  `st.RemoveMissingTracksFromPlaylist(id)` then reloads playlists returning
  `playlistsLoadedMsg{playlists, successMsg}` (localized, using `playlist_missing_removed`
  or `playlist_no_missing`).
- `internal/tui/keys_playlist.go`: `handlePlaylistListAction` case
  `actionPlaylistListRemoveMissing` resolves current playlist (Favorites too,
  since orphan rows can exist there), returns the command.
- `cmd/music-tui/cli_playlist.go`: `playlistJSON` adds `Missing int json:"missing"`.
- Tests: `internal/store/playlist_missing_rows_test.go`,
  `internal/tui/playlist_missing_rows_test.go`, CLI JSON assertion.
