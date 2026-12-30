# Proposal: optimize-marquee-cols-slice

## Why

`colSlice` (used by `Marquee.Render`, `RenderCentered`, `FittedWindow` and
`WriteCentered` for overflowing marquee text) builds the visible window in
a `strings.Builder` without pre-sizing, then when a wide grapheme cluster
would overflow the remaining columns it concatenates `result +=
padRight("", width-col)` — allocating a second string and re-copying the
collected text.  Benchmarks show 4–5 allocs (120–184 B) per call for text
that is a handful of columns wide.

## What Changes

- Pre-size the builder to `width*4` bytes so Latin/ASCII slices need no
  growth.
- Write the trailing space padding directly into the same builder with
  `writeSpaces` instead of concatenating a padded string.

## Impact

- No user-visible change; identical output.
- Pure implementation optimisation (`skip_specs: true`).
