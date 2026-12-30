# Design

- `rewritePositionsFrom(tx, playlistID, ids, start)`: same prepared UPDATE
  loop but `for i := start; i < len(ids); i++`.
- `InsertTrackAt`: INSERT OR IGNORE first with position = len(ids) (appended),
  then rewrite positions from `position` over the mutated ids slice (which
  includes the inserted id at `position`).  If the row already existed
  (duplicate no-op path returns nil before the insert), unchanged behaviour.
  Note: INSERT OR IGNORE with position = len(ids) can conflict on UNIQUE
  (playlist_id, position) if positions are not unique... check schema.
- `MoveTrack`: rewrite from min(from, to) to end.  Positions before that are
  unchanged (gap positions in the middle are irrelevant: they are rewritten
  in the range anyway).
