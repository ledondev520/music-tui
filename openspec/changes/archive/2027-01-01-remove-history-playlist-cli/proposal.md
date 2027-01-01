# Proposal: remove-history-playlist-cli

## Why

Playback history, cumulative play statistics and the append-only play log
can be trimmed per track path or per search query from the CLI, but there is
no way to remove the entries belonging to every track of a playlist — a
natural unit of cleanup (e.g. drop a playlist you deleted long ago, or reset
listening stats for a themed collection) without hand-listing paths.

## What Changes

- Add repeatable `--remove-history-playlist <名称>`,
  `--remove-stats-playlist <名称>` and `--remove-play-log-playlist <名称>`
  selectors (Favorites accepted case-insensitively, combinable with the
  existing path and query selectors via union/dedup).  Unknown playlists
  exit 1; blank playlist names exit 2.
- Existing summaries (`Removed N history entries`, `Removed N play stats`,
  `Removed N play-log entries` and their `Would ...` dry-run previews) are
  unchanged.
- Works with `--dry-run` previews.
