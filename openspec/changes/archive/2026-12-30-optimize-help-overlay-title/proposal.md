# Proposal: optimize-help-overlay-title

## Why

`renderHelpOverlay` builds its title and several static header rows through
`ansiStyled(...)` concatenation, then passes them into
`renderScrollableOverlay`.  These rows are rebuilt every frame even though
the title/divider are mostly static; and the row slices for the help body
are allocated per frame.

## What Changes

- Check the help overlay rendering path for per-frame string allocations
  (title, section rows, footer).  Add a cached title/section row helper or
  write rows directly where straightforward without changing output.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
