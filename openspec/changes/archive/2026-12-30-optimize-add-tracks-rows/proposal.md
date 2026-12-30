# Proposal: optimize-add-tracks-rows

## Why

`renderAddTrackResults` rebuilds the checkmark icon prefix for every visible
result row via `fgColorBold(iconCheck(), mauve) + " "` (a `strings.Builder`
plus `parseHexStop` per row) and leaves the panel builder ungrown, even
though the icon string is constant for every playlist member row on a frame.

## What Changes

- Cache the per-frame `fgColorBold(iconCheck(), mauve) + " "` prefix once
  instead of rebuilding it per row.
- Pre-grow the add-tracks panel builder from the visible result window in
  `renderAddTrackResults` / `renderPlaylistAddPanel`.

## Impact

- No user-visible change; byte-identical output across profiles.
- Pure implementation optimisation (`skip_specs: true`).
