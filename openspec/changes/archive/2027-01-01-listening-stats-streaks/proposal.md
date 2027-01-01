# Proposal: listening-stats-streaks

## Why

Listening statistics report play volume and daily buckets, but not the habit
pattern — how many consecutive days the listener has kept playing. Mature
listening trackers (Last.fm, Spotify Wrapped, GitHub-style streak widgets)
show current and longest activity streaks.

## What Changes

- `store.ListeningStats` gains `CurrentStreak` (`current_streak`) and
  `LongestStreak` (`longest_streak`): the number of consecutive UTC days with
  at least one play ending today (current) and the maximum run across all
  days (longest). Both are 0 for an empty log.
- `--listening-stats` prints `Current streak: N days` and
  `Longest streak: N days` after `Busiest day` (with a singular "1 day").
- The `8` overlay adds the two summary rows after `Busiest day`.

## Impact

- `internal/store/listening_stats.go`, `cmd/music-tui/cli_stats.go`,
  `internal/tui/render_listening_stats.go`, `internal/tui/listening_stats.go`,
  `internal/tui/i18n.go`, `README.md`, tests and specs.
