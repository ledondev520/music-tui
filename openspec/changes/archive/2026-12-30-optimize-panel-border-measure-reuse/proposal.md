# Proposal: optimize-panel-border-measure-reuse

## Why

Allocation profiles of `BenchmarkViewNormal10K` show `renderPanelBorder` and
`measurePanelLines` still allocating once per panel per frame: the measured
line widths slice is heap-allocated, and `clipToTerminalHeight` splits the
whole frame into a string slice with `strings.Split` just to check and cut at
the terminal height. `dividerRow` also allocates a key slice on every cache
lookup because its cache is keyed with `[3]any`.

## What Changes

- `measurePanelLines` fills a caller-provided buffer; `renderPanelBorder`
  reuses a fixed stack buffer for typical panels (falling back to a slice only
  for panels taller than the buffer).
- `clipToTerminalHeight` scans newlines with `strings.IndexByte` and returns
  `s[:cut]` without splitting the frame into lines.
- Retype the border/divider caches from `sync.Map` with composite `any` keys
  to typed int-keyed maps guarded by a `sync.RWMutex`, removing per-lookup
  key boxing allocations.

## Impact

- Capability: TUI panel rendering.
- Pure implementation optimisation (`skip_specs: true`); golden snapshots
  must stay byte-identical.
