# Proposal: optimize-collapsed-status-chips

## Why

`buildCollapsedPlayStatus` renders the compact header status shown when the
mini player is collapsed or the terminal is narrow.  It still builds the
mode icon, title, separator+artist and time as concatenated `ansiStyled`
strings (`modeStr + " " + renderBlock(...) + " " + timeStr`) — many
intermediate allocations per frame in collapsed mode.

## What Changes

- Write the collapsed-status pieces into one pre-sized builder for the
  TrueColor and Ascii profiles when the chosen variant fits: mode icon,
  space, title, separator+artist, space, time; keep the legacy path for
  quantised profiles and the marquee-overflow variant.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
