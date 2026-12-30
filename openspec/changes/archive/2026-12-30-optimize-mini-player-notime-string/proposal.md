# Proposal: optimize-mini-player-notime-string

## Why

`buildMiniPlayerContent`, `buildFullPlayerContent` and
`buildMiniLyricsContent` each render the "mm:ss / mm:ss" time row with
`centerLines(formatTimePair(pos, dur), w, overlay0, false)`: the formatted
time string is allocated by `formatTimePair` and then copied again into a
centred padded string by `centerLines`.  The time pair is a short fixed
string centred in `w` columns, so the centred row can be written straight
into a small builder.

## What Changes

- Add `writeCenteredTimePair(sb *strings.Builder, pos, dur time.Duration, w int, fg string)` that computes the time pair's width (always well
  under 40 columns), and writes the left padding, styled time text and right
  padding directly, matching `centerLines(formatTimePair(...), w, fg, false)`.
- Use it for the mini player, mini lyrics and fullscreen time rows, with a
  per-row builder pre-grown to `w + 64`.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
