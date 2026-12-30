# Proposal: optimize-marquee-centered-writer

## Why

The mini player and fullscreen player render their meta/artist/album rows
as:
`var b strings.Builder; mq.WriteCentered(&b, avail); x := centerLines(b.String(), w, fg, false)`.

`WriteCentered` pads to `avail` into one builder, then `centerLines` copies
the whole line into a second builder (measuring it again) to pad it out to
`w`.  For centred single-line rows where `avail <= w`, the two paddings
compose to one exact padding.

## What Changes

- Add `writeMarqueeCentered(sb *strings.Builder, m *Marquee, width, outerW int, fg string)` that writes the marquee window centred within `outerW`
  columns: when `m.textW <= width`, total padding split as in `centerLines`
  is applied around `m.text`; when the marquee overflows, the `width`-column
  window is centred the same way; then the whole row is styled with `fg`
  exactly as `writeCenterLines` does for the profile.
- Use it in `buildMiniPlayerContent` (meta), `buildFullPlayerContent`
  (artist, album) and `buildMiniLyricsContent` (meta via RenderCentered).

## Impact

- No user-visible change; byte-identical output across profiles (verified by
  an equivalence test and golden snapshots).
- Pure implementation optimisation (`skip_specs: true`).
