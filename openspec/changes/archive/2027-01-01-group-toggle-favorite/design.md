# Design: group-toggle-favorite

- `internal/tui/keys.go` `globalAction` `case actionLike`: when
  `a.activeOvl == overlayNone && a.activeTab == tabLocal && a.view !=
  libraryViewTracks && a.currentView == viewNormal`, resolve the selected
  group `g := a.activeGroups()[a.groupCursor]`, build the member IDs still
  present in `a.tracks` (`a.findTrackByID`), and return
  `a.toggleFavoriteGroup(ids, a.groupTitle(g))` — the existing helper in
  `listening_stats.go` already implements the any-favorited-removes-else-adds
  rule and emits `favoritesGroupChangedMsg`.  Empty selection returns nil.
- `internal/tui/update.go` `favoritesGroupChangedMsg` already refreshes the
  favorites-only filter and status; `setFavoriteMembership` updates row
  hearts, and the playlist list reloads when the Playlist tab is active.  The
  Local group view reads `favoriteSet` directly, so markers refresh on the
  next frame without extra work.
- `internal/tui/listening_stats.go`: no code change needed (helper already
  exists), but move or reuse it as-is.
- Tests: `internal/tui/group_toggle_favorite_test.go` (add all, remove all
  when one favorited, empty group no-op, and existing single-track test
  `TestGroupKeyLikeAndSearchClear` updated to expect the group message).
