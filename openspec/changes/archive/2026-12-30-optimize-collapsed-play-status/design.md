# Design

- `formatDurationSlash(pos, dur)` writes `mm:ss/mm:ss` in a stack buffer
  (reusing writeDuration).
- `buildCollapsedPlayStatus` keeps its drop-order logic untouched; only the
  string construction for the title/artist/time pieces changes.
- Equivalence test compares the collapsed golden rendering across profiles.
