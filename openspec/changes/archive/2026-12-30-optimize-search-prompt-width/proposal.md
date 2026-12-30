# Proposal: optimize-search-prompt-width

## Why

`localTrackListCtx`'s `HeaderTitle` closure recomputes the static search
prompt width by rendering `ansiStyled(iconSearch()+" ", yellow, "", true)`
and measuring it on every frame, even though the prompt prefix is constant
for a given icon set (and in Ascii it is plain text).  The result feeds the
already-cached `staticLibraryHeaderTitle`.

## What Changes

- Cache the search-prompt width per icon set in `App` instead of rebuilding
  and measuring the styled prompt string on every frame.
- Keep TUI behaviour identical: the width is still `strWidth` of the prompt
  in the active profile (same value `staticLibraryHeaderTitle` already
  keys on).

## Impact

- No user-visible change; identical header title output.
- Pure implementation optimisation (`skip_specs: true`).
