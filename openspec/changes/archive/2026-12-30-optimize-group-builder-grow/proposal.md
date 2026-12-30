# Proposal: optimize-group-builder-grow

## Why

`renderGroupList` writes its header, divider and every visible row into a
zero-value `strings.Builder` without pre-sizing, so the buffer grows
repeatedly while rows are written.  The same happens in `renderPlaylistListLevel`
and other panel builders where rows are written directly.

## What Changes

- Pre-grow the `renderGroupList` builder from `innerW` and the visible row
  count before writing header and rows.
- Skip the `strings.TrimRight` copy when the content does not end with a
  newline (already absent after the row loop).

## Impact

- No user-visible change; byte-identical output.
- Pure implementation optimisation (`skip_specs: true`).
