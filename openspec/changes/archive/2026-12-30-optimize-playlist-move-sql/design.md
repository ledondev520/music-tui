# Design

- `playlistPositionsContiguous(tx, playlistID) (n int, ok bool, err error)`
  runs `SELECT COUNT(*), COALESCE(MIN(position),0), COALESCE(MAX(position),-1), COUNT(DISTINCT position) FROM playlist_tracks WHERE playlist_id = ?`.
  Contiguous means `n == 0 || (min == 0 && max == n-1 && distinct == n)`.
- `MoveTrack` fast path: `SELECT position ... track_id=?`; bounds-check
  `position+delta`; `SELECT track_id ... position=?`; two
  `UPDATE ... SET position=? WHERE playlist_id=? AND track_id=?`; commit.
  Falls back to `orderedPlaylistRows` + `rewritePositionsFrom(..., 0)` when the
  playlist has gaps.
- `InsertTrackAt` fast path: membership check, contiguous check, clamp
  `position` to `[0,n]`, range `UPDATE position = position + 1 WHERE
  playlist_id=? AND position>=?`, `INSERT OR IGNORE ... VALUES (?, ?, ?)`,
  commit.  Gap fallback keeps the slice-insert + full rewrite.
- Tests cover multi-step moves, bounds, empty playlists and gap fallback.
