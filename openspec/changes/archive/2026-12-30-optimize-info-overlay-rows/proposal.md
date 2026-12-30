# Proposal: optimize-info-overlay-rows

## Why

`renderInfoOverlay` builds every field row with `ansiStyled` on the label
(plus `strings.Repeat` padding) and `ansiStyled` on each wrapped value
segment, then concatenates them with string `+`.  For TrueColor/Ascii the
label and value segments can be written straight into one builder per row,
removing the intermediate allocations.

## What Changes

- Write the info overlay title row and field rows directly into builders
  for TrueColor and Ascii, keeping the quantised-profile and
  wrapping paths identical.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
