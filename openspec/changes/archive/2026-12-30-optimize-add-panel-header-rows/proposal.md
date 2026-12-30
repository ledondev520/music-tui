# Proposal: optimize-add-panel-header-rows

## Why

`renderPlaylistAddPanel` builds the breadcrumb header (`title + backHint`)
and the search prompt + input row via `ansiStyled` concatenation and then
clips them through `clipToWidth`.  On the common TrueColor/Ascii case
where the rows fit, the styled rows can be written straight into one
builder without intermediate concatenations.

## What Changes

- Write the add-tracks header row (playlist icon, header label, breadcrumb
  separator, playlist name, back hint) and the search prompt row directly
  into a pre-sized builder for TrueColor and Ascii, keeping the existing
  `clipToWidth` fallback when the row exceeds `innerW`.
- Keep the quantised-profile path unchanged.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
