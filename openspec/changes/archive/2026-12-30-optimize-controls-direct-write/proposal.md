# Proposal: optimize-controls-direct-write

## Why

`buildControls` assembles the playback control bar parts into a temporary
`strings.Builder`, converts it to a string with `sb.String()`, and then calls
`centerLines` which starts another builder and copies the whole line again.
The parts themselves are mostly fixed-width glyph strings, so one of the two
builders and the interim string are unnecessary.

## What Changes

- Build the controls bar in a single pre-sized builder sized to the final
  `w` columns, centring it via the same left/right padding arithmetic that
  `writeCenterLines` uses for a single-line block narrower than `w`
  (left = (w - textW) / 2, right = w - textW - left).
- Fall back to the existing `centerLines` path when the controls line is
  wider than `w` or contains a tab/CR, so wrapping and control-character
  handling stay byte-identical.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
