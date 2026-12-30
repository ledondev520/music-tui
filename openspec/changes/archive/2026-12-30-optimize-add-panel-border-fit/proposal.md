# Proposal: optimize-add-panel-border-fit

## Why

`renderPlaylistAddPanel` passes the assembled content to
`renderPanelBorder`, which falls back to lipgloss `Style.Render` whenever
`measurePanelLinesInto` rejects the content (e.g. styled rows whose SGR
sequences leave style active across a line boundary, or a row wider than
innerW).  The add panel's content is composed of rows written with resets
at line ends, but a row that ends without a reset or a wide visible glyph
can push the whole panel into the slow lipgloss path.  Inspecting the
benchmark profile shows most allocations come from lipgloss border
rendering on this panel.

## What Changes

- Trim the panel content trailing newlines / ensure `renderAddTrackResults`
  writes `\n` exclusively between rows (no trailing newline) so
  `measurePanelLinesInto` accepts the content and `renderPanelBorder` takes
  the direct border path; also account for the search prompt and footer
  widths.
- Add a benchmark assertion or test covering the direct border path for
  the add panel.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
