# Proposal: optimize-add-panel-results-prow

## Why

`renderAddTrackResults` writes each visible result row with `writeRowPlain`,
which re-reads `lipgloss.ColorProfile().Name()` for every row.  The
add-tracks panel can render hundreds of visible rows per frame in tall
terminals, so the repeated profile lookup is pure overhead.

## What Changes

- Hoist the active profile name in `renderAddTrackResults`?  `writeRowPlain`
  itself looks up the profile.  Introduce a profile-parameterized variant
  `writeRowPlainProfile(b, profile, prefix, t, midW, rightW, fg, bg, bold)`
  and have `writeRowPlain` delegate with the current profile; the add-panel
  loop resolves the profile once.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
