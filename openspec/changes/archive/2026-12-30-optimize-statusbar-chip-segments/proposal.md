# Proposal: optimize-statusbar-chip-segments

## Why

`renderStatusBar` already resolves `tc := profile == "TrueColor"`, yet
writes the state, retro, chip, queue, message and hint chips through
`writeStyled` (which re-resolves the color profile on every call and
accepts variadic part slices).  Writing the SGR prefix/parts/reset
directly on the known profile path avoids those repeated lookups.

## What Changes

- In the TrueColor/Ascii branch of `renderStatusBar`, replace each
  `writeStyled(&sb, fg, bg, true, parts...)` call with `writeStyledOpen` +
  parts + `"\x1b[0m"` (or plain parts for Ascii), matching the current
  bytes.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
