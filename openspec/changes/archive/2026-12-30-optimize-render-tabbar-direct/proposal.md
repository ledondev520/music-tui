# Proposal: optimize-render-tabbar-direct

## Why

`renderTabBar` builds the tab bar on every normal frame.  For TrueColor it
calls `writeStyled` three times for the active tab (mark, icon+label,
trailing space) and once for each inactive tab, each re-resolving the color
profile; for Ascii it writes pieces directly already.  Hoisting the
profile check and writing the active mark/body/space as a single SGR
segment (matching the legacy bytes) avoids the per-call overhead.

## What Changes

- Check the tab bar TrueColor path emits the exact same SGR segment
  boundaries as the legacy three `writeStyled` calls (or keep boundaries
  and just use `writeStyledOpen`/reset inline with the already-resolved
  `tc` flag).

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
