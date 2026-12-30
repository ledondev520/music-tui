# Proposal: optimize-centering-padding-writes

## Why

Centring and padding helpers (`writeCenterLines`, `joinVertical`, `centerBlock`,
`Marquee.RenderCentered`, lyric rule rows) still build indentation with
`strings.Repeat(" ", n)` or string concatenation.  Each call allocates a
temporary string even though the caller already writes into a
`strings.Builder`; `writeSpaces` exists and emits spaces without allocating.

## What Changes

- Use `writeSpaces` for all builder-bound padding in centring/joining helpers
  and lyric rule rows.
- Build centred marquee output in one builder (`RenderCentered`).

## Impact

- No user-visible change; byte-identical output.
- Pure implementation optimisation (`skip_specs: true`).
