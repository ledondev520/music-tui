# Proposal: cli-playlist-order

## Why

The TUI playlist list can reorder playlists by field (`o`) and reverse the
list (`V`), persisting the new order.  The CLI can move a single playlist
(`--move-playlist`) but cannot sort or reverse the playlist order in bulk,
so scripts cannot reproduce the TUI's list-level ordering.

## What Changes

- `--sort-playlists --sort-by <field>`: reorders all non-Favorites playlists
  by `name` (case-insensitive), `tracks` (descending count), `duration`
  (descending total duration) or `added` (oldest first, unknown times last),
  matching `--list-playlists --sort-by` field semantics; `--sort-desc`
  reverses the result.  Favorites stays pinned first.  Prints
  `Sorted N playlists` (`--dry-run`: `Would sort N playlists`).
- `--reverse-playlists`: reverses the non-Favorites playlist order in place;
  prints `Reversed N playlists` (`--dry-run`: `Would reverse N playlists`).
- Both are one-shot modes, mutually exclusive with other modes; `--sort-playlists`
  without `--sort-by` or with an unknown field exits 2.
