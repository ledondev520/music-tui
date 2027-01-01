## Why

`--stats` / `--stats-json` report track, playlist and history counters, but after adding favorites CLI modes and the append-only play log the summary omits how many tracks are favorited and how many play-log entries feed listening statistics. Users inspecting a database (`--stats`, `--check-db`) have to run extra commands to learn either number.

## What Changes

- `--stats` text output gains `Favorites: N` and `Play log entries: N` lines after `Play history entries`.
- `--stats-json` gains `favorites` and `play_log_entries` integer fields (existing fields unchanged).
- `--check-db` / `--check-db-json` keep their existing shape; no change there.
- Both counters come from `store.PlaylistTrackCount(store.FavoritesPlaylistID)` and `store.PlayLogCount()` (added in round 512); README command table row for `--stats` updated; tests and CHANGELOG updated.

## Capabilities

- `cli-launcher`: library statistics fields.

## Impact

- `cmd/music-tui/cli_stats.go`, tests, README, CHANGELOG.

## Non-Goals

- No new flags, no change to other modes or the database schema.
