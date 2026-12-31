## Why

The listening-statistics overlay (`8`) always shows the full play-log aggregate. Other overlays (queue, recent, top played, duplicates) support `/` filtering, so users comparing listening habits for a particular artist or album must fall back to `music-tui --listening-stats --query`.

## What Changes

- Move the aggregation core into `store.AggregateListeningStats(rows, tracks, query, limit)` so a loaded play log can be re-aggregated in memory; `Store.ListeningStats` becomes a thin wrapper (CLI output unchanged).
- The listening-statistics overlay loads raw play-log rows and library tracks once, then re-aggregates synchronously as the user types in the `/` search input using the shared search semantics (`s:`/`a:`/`t:`/`f:`/`g:`/`y:` prefixes and free text).
- Filtered view: summary, per-day rows and top tracks all reflect only plays of matching tracks; header shows the filter chip when the input is closed; `Esc` clears the filter first and closes on the second press; `Enter` / `e` / `E` operate on the filtered cursor.
- Empty log without filter keeps the existing empty message; a filter with no matching plays shows the `No results for "<query>"` empty state with the clear-filter chip.

## Capabilities

- `playback-history`: listening-statistics overlay filtering.
- `keybinding-system`: `/` and `Esc` filter bindings in the listening-statistics overlay.

## Impact

- `internal/store/listening_stats.go`, `internal/tui/listening_stats.go`, `render_listening_stats.go`, `keymap.go`, `keys.go`, `keys_search.go`, `update.go`, `model.go`, `state.go`, `render.go`, tests.

## Non-Goals

- No change to the CLI flags or JSON schema.
