# Proposal: playlist-prefix-prepend

## Why

Playlists can be appended (`--playlist-add`, `--playlist-add-search`,
`--playlist-insert` at a position, `--merge-playlist`) but there is no direct
"prepend" form for putting new tracks at the front of a playlist, which
means shell scripts must compute `--to-position 0` indirectly or build a
temporary M3U.  A dedicated prepend is a common playlist operation (e.g.
"add this artist's tracks to the top of my queue playlist").

## What Changes

- `--playlist-prepend <名称> --track <路径>…`: inserts the resolved library
  tracks, in argument order, at position 0 of the named playlist, skipping
  tracks already present; prints `Prepended N tracks to <名称>` /
  `Would prepend N tracks to <名称>` with `--dry-run`.
- `--prepend-playlist <源> --into-playlist <目标>`: inserts all tracks of the
  source playlist (in source order, honoring `--query` / `--sort-by` /
  `--limit`) at the front of the destination playlist, skipping tracks
  already there; creates the destination playlist when missing (unique
  suffix on collision) just like `--merge-playlist`; prints
  `Prepended N tracks into <目标>` / dry-run preview.
- Both are one-shot modes, mutually exclusive with other modes; missing
  paths/names exit 2.
