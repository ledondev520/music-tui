# Proposal: optimize-lyrics-scroll-grow

## Why

`renderLyricsScroll` grows its builder lazily on every `writeCenterLines`
call (one Grow per row, re-copying the accumulated buffer as it doubles), and
`renderLyricsPlain` builds every row as `centerLines(...) + "\n"`
(single-use string allocations per row).  Both paths render `h` full-width
rows every frame in the fullscreen lyrics and mini-lyrics panels.

## What Changes

- Pre-grow the scroll builder to the full row area (`h * (w + 64)`) before the
  loop so the per-row `Grow` calls become no-ops.
- Rewrite `renderLyricsPlain` to append rows through `writeCenterLines` and
  `WriteByte('\n')` into a pre-sized builder instead of concatenating a
  per-row string.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
