# Design: track-jump-top-bottom

- Registry: add `actionQueueMoveTop` (`queue.move_top`, `T`), `actionQueueMoveBottom`
  (`queue.move_bottom`, `B`), `actionPlaylistMoveTop` (`playlist.move_top`, `T`),
  `actionPlaylistMoveBottom` (`playlist.move_bottom`, `B`),
  `actionPlaylistListMoveTop` (`playlist.list_move_top`, `T`),
  `actionPlaylistListMoveBottom` (`playlist.list_move_bottom`, `B`), all
  `groupObject` after the existing move-down/up bindings.
- Queue: `moveQueueCursorUndoableTo(target)` swaps the selected entry with
  its target slot using the same snapshot + expected validation as
  `moveQueueCursorUndoable`.
- Playlist tracks: reuse `undoRemove` with `undoKindOrder`: `order` is the
  pre-move sequence, `target` the post-move sequence, `cursorID` the moved
  ID; persist with `cmdMoveTrackToPosition` (`st.MoveTrackToPosition`).
- Playlist list: build the moved order with a helper similar to
  `movedPlaylistOrder` (target 0 or len-1), snapshot in `undoDelete` with
  `undoPlaylistKindMove`, update `a.playlists` order and cursor, then call
  `cmdReorderPlaylists`.
- i18n keys `hint_move_top`, `hint_move_bottom`, `action_move_track_top`,
  `action_move_track_bottom`, `action_move_playlist_top`,
  `action_move_playlist_bottom` in EN and ZH.
