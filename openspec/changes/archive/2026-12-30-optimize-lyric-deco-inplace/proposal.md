# Proposal: optimize-lyric-deco-inplace

## Why

`renderLyricsScroll` renders the decorated centre lyric line by calling
`renderActiveLyricLine`/`renderBrowseCursorLine`, which return a freshly
built string, and then appends that string to the scroll builder — an extra
builder, an extra copy of the row, and its final string allocation on every
frame.  Both helpers also allocate the repeated rule text and an
intermediate `strings.Builder` that could be written straight into the
caller's builder.

## What Changes

- Split `renderActiveLyricLine`/`renderBrowseCursorLine` into writer-style
  helpers (`writeActiveLyricLine`, `writeBrowseCursorLine`) that append the
  decorated row straight into the lyrics scroll builder; keep the string
  returning variants as thin wrappers for tests and any other callers.
- Reuse a single `strings.Builder` for the rule text and write the rule
  gradients once per row (the existing gradientText rule path is retained).

## Impact

- No user-visible change; byte-identical output across profiles and golden
  snapshots.
- Pure implementation optimisation (`skip_specs: true`).
