# Proposal: optimize-fitwidth-ascii-truncate

## Why

`fitWidth` and `fitWidthLeft` handle overflowing text via
`ansi.Truncate`, which walks grapheme clusters even for plain ASCII
titles/artists.  Long ASCII track names overflow the middle column on
almost every frame, so this path is hot.  For printable ASCII the
truncated result is `s[:w-1] + "…"` (width exactly w), the same fast
path `truncate` already takes; the post-truncation width re-check can be
skipped because the width is known.

A small shared `isPrintableASCII` helper also replaces the duplicated
inline ASCII checks in `truncate`, `wrapText` and `colSlice`.

## What Changes

- Add `isPrintableASCII(s string) bool` in `render.go` and reuse it in
  `truncate`, `wrapText` (`render.go`) and `colSlice` (`marquee.go`).
- Add the printable-ASCII overflow branch to `fitWidth` and
  `fitWidthLeft` before deferring to `ansi.Truncate`.

## Impact

- No user-visible change; byte-identical output (`skip_specs: true`).
