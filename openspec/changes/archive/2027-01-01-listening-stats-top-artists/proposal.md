## Why

Listening statistics currently report the top 5 tracks by play count, but not which artists dominate listening time. Other personal music players and scrobblers (e.g. Last.fm, Spotify Wrapped) surface a top-artists ranking alongside top tracks, and the play log already has the data.

## What Changes

- Extend the shared aggregation (`store.AggregateListeningStats`, thus `Store.ListeningStats`, `--listening-stats[-json]` and the TUI `8` overlay) with `top_artists`: the 5 artists with the most plays, counting plays of every track whose artist (falling back to album artist, sanitized) matches case-insensitively; ordered by plays desc, then artist name asc, then key asc. Tracks with neither artist nor album artist are grouped under an empty label and excluded from the artist ranking.
- `--listening-stats` text output gains `Top artist: <artist>\t<plays>` lines after the track lines; JSON gains `"top_artists": [{"artist", "plays"}]` (always an array, `[]` when empty).
- The TUI listening-statistics overlay gains a `Top artists` section (rendered between `Top tracks` and the footer) and `listeningStatsHeaderRows` accounts for it; filter queries restrict artists the same way as tracks.
- README command-line and feature rows, specs and tests updated.

## Capabilities

- `cli-launcher`: top artists in `--listening-stats` text / JSON.
- `playback-history`: listening statistics aggregation and TUI overlay top-artists section.

## Impact

- `internal/store/listening_stats.go`, `cmd/music-tui/cli_stats.go`, `internal/tui/listening_stats.go`, `render_listening_stats.go`, `i18n.go`, tests, README, CHANGELOG.

## Non-Goals

- No new CLI flags; `--query` / `--limit` semantics are unchanged (`--limit` still only truncates day rows).
