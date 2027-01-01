# Proposal: listening-stats-top-albums

## Why

Listening statistics already rank top tracks and top artists. Mature music
players (Last.fm, Plex, streaming year-end reviews) also surface a top-albums
ranking so listeners can see which albums they return to most.

## What Changes

- `store.AggregateListeningStats` / `ListeningStats` gain `TopAlbums`
  (`top_albums`): top 5 albums by plays, keyed by lower-cased album and
  artist label, tracks without an album excluded.
- `--listening-stats` prints `Top album: <专辑><TAB><艺术家><TAB><次数>` lines.
- The `8` listening-statistics overlay renders a `Top albums` section after
  `Top artists`, re-aggregated by the `/` filter.

## Impact

- `internal/store/listening_stats.go`, `cmd/music-tui/cli_stats.go`,
  `internal/tui/render_listening_stats.go`, `internal/tui/listening_stats.go`,
  `internal/tui/i18n.go`, `README.md`, tests and specs.
