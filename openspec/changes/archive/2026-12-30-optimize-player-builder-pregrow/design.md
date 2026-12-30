# Design

- In `buildMiniPlayerContent`: `tb.Grow(titleAvail + 64)`, `mb.Grow(metaAvail + 64)`.
- In `buildFullPlayerContent`: `tb.Grow(avail + 64)`, `lb.Grow(w + 64)`.
- In `buildMiniLyricsContent`: `tb.Grow(titleAvail + 64)`, `mb.Grow(metaAvail + 64)`.
- Builders are reused with Reset (e.g. lb recycled between artist and album),
  so grow once before the first use.
