# Proposal: optimize-statusbar-static-chips

## Why

`renderStatusBar` builds the state chip, retro chip, chip/8-bit chip,
queue chip, message and every hint chip with `writeStyled(...)` calls that
each emit their own SGR prefix/reset per segment.  For TrueColor the
common frame writes the same hint chips every frame; `writeStyled` calls
per hint are many small SGR segments.  Checking the hot loop in
`renderStatusBar` for avoidable allocations (e.g. `hintWidth` calls,
`a.statusMsg` truncation, and `renderStatusBarQuantized`) can help.

## What Changes

- Inspect `renderStatusBar` and `hintWidth`/`shortHints` for per-frame
  allocations and hoist/streamline where safe (e.g. avoid repeated
  `strWidth`/`truncate` work; write the scanning progress label without
  `fmt.Sprintf`).

## Impact

- No user-visible change; byte-identical output.
- Pure implementation optimisation (`skip_specs: true`).
