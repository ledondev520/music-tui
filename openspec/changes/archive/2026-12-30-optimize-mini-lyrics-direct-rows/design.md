# Design

- Fast path requires TrueColor or Ascii, `w >= 4`, and a writable meta
  marquee (`m.text != ""`, `m.textW <= w-2`, no tabs/CRs) and controls
  fitting `w`.
- Lyrics area: `centerBlock(spinner/placeholder, w, lyricsH)` is centred
  row-by-row in a single pass; `renderLyricsScroll` returns `lyricsH` rows
  of width `w` (view uses the same pre-grow).  Each lyrics row is written
  with its existing width followed by a `'\n'`; the direct builder writes
  the lines directly and appends the below rows.
- The 9 rows below the lyrics area are `` ("", title, meta, "", bar,
  time, "", controls, "") `` padded to `w`, matching `joinVerticalCenter`
  in TrueColor/Ascii where each block already has width `w`.
- Equivalence test compares direct and legacy against profiles, widths,
  heights and states.

## Risks

- `renderLyricsScroll` may emit styled rows wider in bytes than `w`; we
  reuse the same row counts and widths as the legacy path.
