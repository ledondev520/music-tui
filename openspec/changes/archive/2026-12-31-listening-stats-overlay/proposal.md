## Why

`--listening-stats` reports per-day listening aggregates and top tracks from the append-only play log, but inside the TUI there is no equivalent overview: users must exit and run a one-off CLI command. Recent/top-played overlays only show deduplicated history and cumulative counts, not listening time or per-day activity.

## What Changes

- Move the play-log aggregation into `internal/store` (`Store.ListeningStats(query, limit)`) so the CLI and the TUI share one implementation; CLI output is unchanged.
- New `library.listening_stats` action bound to `8` globally opens a listening-statistics overlay: summary (total plays, total listening time, busiest UTC day), per-day rows (date, plays, duration) and the top 5 tracks by plays.
- The overlay supports navigation (`j`/`k`/`g`/`G`/PageUp/PageDown), `Enter` to play the selected top track, `e`/`E` to enqueue it, and `Esc` to close; empty log shows a localized empty message and only the close chip.
- Help overlay, README generated key table, golden help fixtures, i18n (EN/ZH) and README feature table are updated.

## Capabilities

- `playback-history`: new listening-statistics overlay requirement.
- `keybinding-system`: new `library.listening_stats` binding and overlay key set.

## Impact

- `internal/store/listening_stats.go` (new), `cmd/music-tui/cli_stats.go`, `internal/tui/listening_stats.go` (new), `state.go`, `app.go`, `model.go`, `keymap.go`, `keymap_display.go`, `keys.go`, `update.go`, `render.go`, `render_overlays.go`, `i18n.go`, tests, README.

## Non-Goals

- No editing or clearing of the play log from this overlay (existing clear-stats/history actions stay where they are).
- No new CLI flags or JSON schema changes.
