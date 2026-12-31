## Why

The frame profile (`BenchmarkViewNormal10K`) is dominated by the bordered panel renderers: `renderCenteredPanelBorder` and `measurePanelLinesInto` (called by `renderPanelBorderBlock`) each scan the whole content again to validate SGR safety and measure display widths, and then each renderer re-walks the content with `strings.IndexByte` to split lines while writing rows. Every frame pays three scans of the same bytes for the right panel and two for the left panel.

## What Changes

- Introduce one shared line-layout helper that validates content for the direct-border path once and records per-line widths together with line boundaries (offsets) and the content-length-derived Grow budget.
- `renderPanelBorderBlock` and `renderCenteredPanelBorder` reuse that layout instead of scanning content themselves, and write each line by slicing at the recorded boundaries.
- `measurePanelLinesInto` stays as a thin wrapper over the shared layout so existing callers/tests keep the same contract.
- Output stays byte-identical for every profile (TrueColor / Ascii / quantised), including CJK, SGR, tabs/CR and the over-wide fallback to lipgloss style rendering.

## Capabilities

- `app-shell`: rendering output equivalence requirement for the panel fast paths.

## Impact

- `internal/tui/render.go` only; new equivalence tests and a benchmark comparison.

## Non-Goals

- No change to border glyphs, padding semantics, fallback conditions or frame layout.
