# Design: listening-stats-top-albums

- Album identity: sanitized `Track.Album` (trimmed, control characters
  stripped) combined with `listeningStatsArtistLabel`; key is both lower-cased
  so case variants merge. Tracks with an empty album label are skipped.
  Display name keeps the first seen spelling for each key.
- Ordering: plays desc, then album (lower) asc, then artist (lower) asc; cap
  at `ListeningStatsTopLimit` (5). Empty result is a non-nil empty slice so
  JSON emits `[]`.
- Text line: `Top album: <album>\t<artist>\t<plays>` emitted after the top
  artist lines. JSON field `top_albums` with `artist`, `album`, `plays`.
- TUI: `listeningStatsAlbumRows()` mirrors `listeningStatsArtistRows()`;
  rows render numbered album labels (`<album> · <artist>`) with the play
  count using the existing `listening_plays` keys. The `/` filter
  re-aggregates the whole struct so the album ranking narrows with the query.
