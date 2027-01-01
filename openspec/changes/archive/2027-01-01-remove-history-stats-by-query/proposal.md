# Proposal: remove-history-stats-by-query

## Why

`--remove-history`, `--remove-stats` and `--remove-play-log` only accept exact
track paths, so curating listening data for a large set of tracks (e.g. every
track of a genre or artist) requires listing every file.  Home/dashboard-style
library tools let users purge listening history or statistics by filter.

## What Changes

- Add repeatable `--remove-history-search <query>`,
  `--remove-stats-search <query>` and `--remove-play-log-search <query>`
  using the shared search syntax to match library tracks, then remove the
  matching tracks' entries from the recently-played history, the cumulative
  play statistics or the append-only play log respectively.
- Combine cleanly with the existing path-based `--remove-history`,
  `--remove-stats` and `--remove-play-log` in a single pass; `--dry-run`
  prints the same `Would remove N ...` previews; empty queries exit 2.
- Each flag is its own one-shot mode; conflicts with other modes exit 2;
  help output is updated.
