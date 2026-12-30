# Proposal: optimize-truncate-fit-fastpath

## Why

`truncate(s, maxW)` in `internal/tui/render.go` is called on every visible
track row (via `renderSharedTrackList` mid text), on the mini player lyric
line and on the playlist/group lists.  Even though the implementation checks
`strWidth(s) <= maxW` first, non-fitting ASCII strings go through
`ansi.Truncate`, which allocates a parser and scans grapheme clusters.  For
plain ASCII (no ESC, no tabs) the cut is deterministic and can be written by
byte slicing without any ANSI/grapheme machinery.

## What Changes

- Add an ASCII fast path to `truncate`: when the string has no ESC/tab/CR
  bytes and contains only ASCII printable bytes, and the display width
  exceeds `maxW`, slice to `maxW-1` bytes plus "…" (matching
  `ansi.Truncate`'s grapheme-aware behaviour for single-width ASCII).
- Keep `ansi.Truncate` for any non-ASCII or escape-containing input.

## Impact

- No user-visible change; identical truncation results.
- Pure implementation optimisation (`skip_specs: true`).
