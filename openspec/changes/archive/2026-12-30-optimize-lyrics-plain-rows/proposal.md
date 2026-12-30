# Proposal: optimize-lyrics-plain-rows

## Why

`renderLyricsPlain` writes each visible plain lyric row through
`writeCenterLines(&sb, truncate(lines[idx].Text, w), w, subtext0, false)`,
allocating a truncated string per row and re-scanning the single line's
width inside `writeCenterLines` (which also handles multi-line strings,
newline scans and per-profile fallbacks).  Each row here is a single
truncated line of known width `<= w`; the centred row (left/right padding
plus styled text) can be written directly into the pre-sized row builder,
including the Truncate for TrueColor/Ascii.

## What Changes

- Add a `writeCenteredSingleLine(sb, text, w, fg)` fast path for the
  TrueColor/Ascii single-line case: truncate to `w` (plain-ASCII fast
  `truncate` still used), compute `tw := strWidth(line)`, write left
  padding `(w-tw)/2`, text (styled when TrueColor fg non-empty), right
  padding; fall back to `writeCenterLines` for quantised profiles or
  tabs/CRs.
- Use it in `renderLyricsPlain` for each row, including empty/padding rows
  (write `w` spaces directly when text is empty).

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
