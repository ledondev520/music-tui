## Why

The allocation profile of `BenchmarkViewNormal10K` still shows `fmt.Sprintf` as a per-frame allocator: the quantised status-bar path builds its queue chip with `fmt.Sprintf(T("queue_count"), len(a.ids))` every frame, and several render helpers (`formatScanProgress`, the group-list count column in `render_tab_groups.go`) format counts through `fmt` where the plain-profile status bar already avoids it.

## What Changes

- Shared `formatCountTemplate(tmpl string, n int) (string, bool)` helper: fills a single-`%d` template without `fmt` (prefix + `writeIntBytes` + suffix); returns false for other templates so callers fall back to `fmt.Sprintf` unchanged.
- Quantised status-bar queue chip (`renderStatusBarQuantized`) uses it instead of `fmt.Sprintf`; plain-profile `queue_count` path keeps its direct builder.
- Group-list header count (`render_tab_groups.go`) and its column-width measurement use the helper when the template is a plain single `%d`, falling back to `fmt.Sprintf` for custom templates.
- Equivalence tests for both languages over many counts plus custom templates.

## Capabilities

- `app-shell`: status-bar and group-header count formatting equivalence.

## Impact

- `internal/tui/render_statusbar.go`, `internal/tui/render_tab_groups.go`, `internal/tui/render.go` (helper), tests.

## Non-Goals

- No visual change.
