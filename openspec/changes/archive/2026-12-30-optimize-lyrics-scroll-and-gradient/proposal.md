# Proposal: optimize-lyrics-scroll-and-gradient

## Why

`BenchmarkViewFullscreen10K` allocates ~165 objects per frame, with almost all
of it in the lyrics scroll loop and `gradientTextBg`:
- every lyric row appends `rendered + "\n"` (a fresh string per row) into the
  scroll builder;
- `gradientTextBg` copies the gradient stops slice via `make([]rgbStop, ...)`
  when the caller passes the default palette as variadic arguments, and
  `strWidth(string(r))` allocates for every non-ASCII rune.

## What Changes

- Append rendered lyric lines with `WriteString(rendered)` + `WriteByte('\n')`
  instead of concatenating a newline into a new string.
- In `gradientTextBg`, detect the default palette by comparing against the
  package-level `gradientColors` slice contents without allocating a new stops
  slice (use the pre-parsed `gradientStops`), and avoid `string(r)` in the
  non-ASCII width lookup by encoding the rune into a stack buffer.
- Let `centerLines` write into a caller-provided builder (`writeCenterLines`)
  so the lyric row path doesn't build an intermediate string before appending.

## Impact

- Capability: TUI fullscreen lyrics and gradient text.
- Pure implementation optimisation (`skip_specs: true`); golden snapshots
  must stay byte-identical.
