# Proposal: optimize-lyrics-truncate-once

## Why

`renderLyricsScroll` truncates every visible lyric line with
`truncate(lines[idx].Text, w)` before dispatching to the decorated row
writers.  `truncate` calls `strWidth(s)` first (fast for ASCII, grapheme
walk for CJK/emoji), and the decorated writers then call `strWidth(text)`
again to centre it.  For lines that already fit `w` (the common case),
this measures every line twice per frame.

## What Changes

- Avoid the duplicate width scan: add a `truncateToWidth(s, w)` helper (or
  let `truncate` remain) — specifically, in `renderLyricsScroll`, cache
  each line's display width once when lyrics are loaded (`maxLineWidth`
  already walks lines at load time) or pass the already-measured width.
  Simpler: make the decorated writers accept the pre-truncated text and
  skip re-measuring only when the caller passes a known width.

## Impact

- No user-visible change; byte-identical output.
- Pure implementation optimisation (`skip_specs: true`).
