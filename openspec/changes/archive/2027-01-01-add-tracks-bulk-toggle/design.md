# Design: add-tracks-bulk-toggle

- `keymap.go`: new `actionAddTracksToggleAll ActionID = "playlist.add_tracks_toggle_all"`,
  bound to `ctrl+a` in `scopeInputAddTracks` (groupPrimary, after
  `actionAddTracksToggle`), label key `hint_add_all`, desc key
  `action_add_tracks_toggle_all`.
- `keys_playlist.go` `handleAddTracksAction`: new case iterating
  `a.addResults`; compute current membership for each track using the same
  `inPlaylist` logic as the single toggle (pending `addDelta` overrides the
  loaded playlist set).  If any listed track is currently absent -> add mode:
  for each absent track set `addDelta[id] = +1` (or clear a pending `-1`) and
  call `cmdAddTrackToPlaylist`; skip already-present ones.  Else remove mode:
  for each present track set `addDelta[id] = -1` (or clear a pending `+1`)
  and call `cmdRemoveTrackFromPlaylist`.  Accumulate a `tea.Batch` preserving
  order.
- `keymap_display.go`: add `actionAddTracksToggleAll` to
  `scopeInputAddTracks` short slot list (6th slot) so the footer chip shows.
- i18n EN "Toggle all" / "Add or remove every listed track", ZH "全部切换" /
  "添加或移除当前列出的全部曲目".
- New test `internal/tui/add_tracks_toggle_all_test.go`.
