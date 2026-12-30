# Proposal: optimize-progress-bar-inline

## Why

`buildMiniPlayerContent`, `buildFullPlayerContent` and
`buildMiniLyricsContent` each render the progress bar via
`centerLines(a.progressBarLine(w-4, pct), w, "", false)`, which allocates a
`progressBarLine` builder, its string, and then passes that string through
`centerLines`/`writeCenterLines` which measures it and allocates a second
padded string.  Under Ascii (test default) and TrueColor the bar already
knows its exact width, so the intermediate string is pure overhead.

## What Changes

- Add `writeCenteredProgressBar(sb, barW, outerW, pct)` that writes the bar
  (via `writePlaybackProgressBar` or the model fallback into a stack-sized
  scratch builder when needed) directly centred in `outerW` columns,
  reproducing `centerLines(progressBarLine(barW, pct), outerW, "", false)`
  byte-for-byte.
- Use it in the three mini/full player content builders.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
