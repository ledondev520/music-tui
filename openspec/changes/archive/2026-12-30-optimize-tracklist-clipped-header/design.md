# Design

- In `renderSharedTrackList` fallback branches, replace
  `strings.Repeat(" ", gap)` with a builder + `writeSpaces`?  `clipToWidth`
  takes a string; build the concatenation in a `strings.Builder` grown to
  the sum of parts, writing `writeTrackListCount(&b, playPos, total,
  overlay0)` (already handles TrueColor/Ascii/quantised) and `writeSpaces`
  for the gap.  Then call `clipToWidth(b.String(), innerW)`.
- Verify equivalence with the existing search/collapsed tests and golden
  snapshots.
