# Proposal: optimize-search-prompt-row

## Why

In the search-active branch of `renderSharedTrackList`, the prompt
`ansiStyled(iconSearch()+" ", yellow, "", true)` is rebuilt every frame and
concatenated with the textinput view before `clipToWidth`.  For TrueColor
and Ascii when the row fits, the prompt and input view can be written into
one pre-sized builder without an intermediate styled string.

## What Changes

- Write the search prompt row (`icon + space + input view`) into a
  pre-sized builder for TrueColor/Ascii, falling back to the legacy
  `clipToWidth(prompt + view, innerW)` when the row overflows or the profile
  is quantised.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
