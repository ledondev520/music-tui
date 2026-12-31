## Why

Every list-like overlay (queue, recently played, most played) can export its tracks to M3U with `w`, but the listening-statistics overlay (`8`) cannot. Separately, `ARCHITECTURE.md`'s state-ownership table omits the overlay state groups added in recent rounds (`RecentState`, `TopPlayedState`, `DuplicatesState`, `ListeningStatsState`), so it no longer describes who owns overlay state.

## What Changes

- New `listening_stats.export_m3u` action bound to `w` in the listening-statistics overlay. It exports every played track (matching the active filter when one is applied) ordered by play count descending, then title, then ID, to `<data dir>/exports/Listening stats.m3u`, using the same `cmdExportTracks` path as the other overlays.
- Add `store.ListeningStatsTracks(rows, tracks, query)` returning the played tracks in that order (shared ordering with the top-track list).
- Update `ARCHITECTURE.md`: state-ownership table lists the recent / top-played / duplicate-report / listening-stats state groups and the overlay state-ownership rule; refresh the "Last verified" date.
- README generated key table and CHANGELOG updated.

## Capabilities

- `keybinding-system`: `listening_stats.export_m3u` binding and export behaviour.
- `app-shell`: architecture document state-ownership coverage invariant.

## Impact

- `internal/store/listening_stats.go`, `internal/tui/keymap.go`, `keymap_display.go`, `listening_stats.go`, `i18n.go`, `ARCHITECTURE.md`, tests, README.

## Non-Goals

- No CLI change; `--listening-stats` output stays identical.
