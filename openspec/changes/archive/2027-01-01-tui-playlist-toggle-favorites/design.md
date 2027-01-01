# Design: tui-playlist-toggle-favorites

- `keymap.go`: add `scopePlaylistList` to the `actionLike` scopes, keeping
  `hint_like_toggle` label.
- `keys.go` `globalAction` `case actionLike`: when
  `a.activeOvl == overlayNone && a.activeTab == tabPlaylist && a.depth ==
  playlistDepthList`, resolve `pl := a.currentPlaylist()`; if `pl.ID == ""`
  return nil; otherwise return `a.cmdToggleFavoritePlaylist(pl.ID)` and
  handled=true. Existing single-track / group-overlay paths unchanged.
- `actions_playlist.go`: `cmdToggleFavoritePlaylist(playlistID string) tea.Cmd`
  loads `GetPlaylistTracks` in the command, collects IDs, checks membership
  of each ID in Favorites, and returns `favoritesGroupChangedMsg` with
  added/removed ids, `favorite`, `changed`, and `label` set to the localized
  summary (`Favorited N tracks` / `Unfavorited N tracks`, via T keys
  `favorites_group_added` / `favorites_group_removed`). Reuse the existing
  mutation loop pattern from `toggleFavoriteGroup`.
- `update.go` `case favoritesGroupChangedMsg`: after applying membership, if
  `a.activeTab == tabPlaylist || a.favoritesOnly`, return `cmdLoadPlaylists()`
  (and keep existing favoritesOnly filter refresh). Status text uses label
  with heart icon as today.
- i18n keys: `favorites_group_added`, `favorites_group_removed` (EN/ZH).
- Tests: `internal/tui/playlist_toggle_favorites_test.go`.
