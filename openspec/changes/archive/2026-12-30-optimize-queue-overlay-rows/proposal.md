# Proposal: optimize-queue-overlay-rows

## Why

`BenchmarkRenderQueueOverlay200` allocates ~148 objects per frame, almost all
in the visible queue rows: each row is built with `fmt.Sprintf("%2d  %s")`,
padded with `padRight` (another allocation), and then wrapped with
`ansiStyled` (a third). The overlay also allocates the `visibleBody`,
`hintRowsRendered` and `all` slices on every frame.

## What Changes

- Build each queue row in a single `strings.Builder`: right-aligned row
  number (2 columns), two spaces, title · artist, padded to `innerW` via
  `writeSpaces`, and styled once with `writeStyledOpen`/reset (TrueColor) or
  `ansiStyled` (other profiles).
- Pre-size the `visibleBody`/`all` slices and avoid the extra `hintRowsRendered`
  copy when no scroll indicator is needed.

## Impact

- Capability: TUI queue overlay rendering.
- Pure implementation optimisation (`skip_specs: true`); golden snapshots
  must stay byte-identical.

## Additional fix

While rewriting the selected-row path, we noticed the old code passed the row's
content string as the foreground colour argument
(`ansiStyled(..., text, surface0, true)` where `text` was the content
variable), so malformed hex fell back to plain white. The new code uses the
`text` colour constant (#CDD6F4), matching the track-list selected rows.
