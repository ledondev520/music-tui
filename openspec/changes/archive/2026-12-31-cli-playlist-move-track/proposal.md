# CLI move a playlist track to a position

## Why
Playlists can be sorted or shuffled from the CLI, but moving one existing track to an explicit position (the TUI `J`/`K` reorder concept) requires hand-editing M3U files. Add a targeted one-shot mode mirroring `--move-playlist`.

## What Changes
- New `--move-playlist-track <name> --track <path> --to-position <n>`: moves the named playlist's track at path to the zero-based position n (clamped to bounds), backed by a new `Store.MoveTrackToPosition`; prints `Moved <title> to position <n>` (1-based); `--dry-run` prints `Would move <title> to position <n>`.
- `--track` and `--to-position` now also pair with `--move-playlist-track`; unresolvable playlist/track or a track not in the playlist exits 1, bad argument combinations exit 2.
