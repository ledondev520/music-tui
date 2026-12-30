# Proposal: optimize-status-tab-builder

## Why

Allocation profiles of `BenchmarkViewNormal10K` show the status bar and tab
bar still building many intermediate strings per frame: every hint label and
key is wrapped with `ansiStyled` after concatenating spaces around it, the
status prefix and final line are concatenated again, and the tab bar builds
styled parts through `ansiStyled` and `joinHorizontalTop` before `padRight`
re-copies the result.

## What Changes

- Build the status bar line directly into one `strings.Builder`: emit the
  outer overlay0 wrap for TrueColor once, write the prefix parts plain, use
  `writeStyled` for each chip and hint (key and label) without intermediate
  concatenations, and write the closing reset.  Other colour profiles keep
  the existing lipgloss-quantised path.
- Build the tab bar directly into one builder with `writeStyled` and pad to
  the terminal width in place, removing the parts slice and double copy.

## Impact

- Capability: TUI status bar and tab bar rendering.
- Pure implementation optimisation (`skip_specs: true`); golden snapshots
  must stay byte-identical.
