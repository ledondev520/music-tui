# Proposal: optimize-centered-gradient-writer

## Why

`centeredGradientText(text, avail)` is used for the mini/full player title
row each frame.  It runs `gradientText` on the fitted window, allocates the
gradient string, then starts a second builder to add the left/right centring
padding and converts it to a string.  The gradient builder's per-rune output
is already written with direct ANSI escapes, so the extra copy is avoidable.

## What Changes

- Add `writeCenteredGradientText(sb *strings.Builder, text string, avail int)`
  that trims, computes the padding and emits the left padding, the gradient
  runes, and the right padding straight into the caller's builder.  Reuse the
  shared gradient rune writer `writeGradientTextBg` extracted from
  `gradientTextBg`.
- `centeredGradientText` becomes a thin wrapper around the writer for
  existing callers.
- Use the writer in `buildMiniPlayerContent` and `buildFullPlayerContent`
  where the surrounding composition can hold its own builders.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
