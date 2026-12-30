# Proposal: optimize-overlay-clip-double-check

## Why

`renderScrollableOverlayLazy`'s `clipRow` closure checks
`!ContainsAny && strWidth <= innerW` and returns early; otherwise it calls
`clipOverlayRow`, which repeats the exact same predicate before rendering
with the MaxWidth style.  Overflow rows therefore scan twice for no gain.

## What Changes

- Have `clipRow` render with the MaxWidth style directly once the fast
  check fails; `clipOverlayRow` remains for its unit test.

## Impact

- No user-visible change; byte-identical output (`skip_specs: true`).
