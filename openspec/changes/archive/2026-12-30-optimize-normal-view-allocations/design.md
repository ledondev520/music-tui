# Design

- `App.cachedLocalCtx TrackListContext` + `localCtxReady bool`; same for
  `cachedPlaylistCtx`. Built lazily on first use.
- `App.hintsScratch [8]keyHint`, `keptScratch [8]keyHint`; `shortHints` fills
  `hintsScratch[:0]`; `dropShortHints` is called with the scratch result and
  copies into a fresh slice only if it drops items (dropping is rare: only on
  narrow terminals). Tests that compare hint slices still get independent
  slices when copied.
- Header fast path measures each segment once; if the sum fits, writes
  `title`, `count`, `filterChip`, `rightAnnotation` directly to `sb`; the
  collapsed playStatus branch keeps its gap computation and writes via
  `clipToWidth` only when needed (gap >= 1 keeps total <= innerW normally).
