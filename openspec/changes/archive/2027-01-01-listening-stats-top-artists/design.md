## Context

`AggregateListeningStats(rows, tracks, query, limit)` iterates the play-log rows once, matching tracks against `query` and accumulating per-day buckets and per-track counts. `ListeningStats` is marshalled directly for `--listening-stats-json`.

## Decisions

- Add `ListeningStatsTopArtist{Artist string; Plays int}` and `TopArtists []ListeningStatsTopArtist` with JSON tag `top_artists`, always initialised to an empty slice.
- Artist label for a track: sanitized `Artist`, else sanitized `AlbumArtist`, else "". Group key is the lower-cased label; empty labels are skipped. Ranking sorted by plays desc, then label asc, then key asc; capped at `ListeningStatsTopLimit` (5).
- CLI text adds `Top artist: <artist>\t<plays>` per entry after the `Top:` track lines.
- TUI overlay: after the top-track rows a `Top artists` heading and one row per artist (`name` left, `N plays` right, no cursor/highlight); `listeningStatsHeaderRows` adds `1 + len(TopArtists)` when plays > 0; `listeningStatsTotalRows` includes them. i18n key `listening_top_artists` EN "Top artists" / ZH "最常播放艺术家".

## Risks

- Existing tests pin the exact `--listening-stats` text and JSON; update them for the new lines/field. Empty logs emit `"top_artists": []`.
