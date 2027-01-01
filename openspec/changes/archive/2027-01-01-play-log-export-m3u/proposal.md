# Proposal: play-log-export-m3u

## Why

`--play-log` lists raw play-log rows but there is no way to dump the played
tracks (in listening order, with repetitions collapsed? or as a playlist) to
an M3U file for use in an external player, the same way `--listening-stats`
offers `--listening-stats-export`. Parity between the two journal views is
the natural completion of last round's `--play-log`.

## What Changes

- New modifier `--play-log-m3u <path>` (requires `--play-log` or
  `--play-log-json`, non-empty path; else exit 2): writes the listed rows'
  library tracks as an extended M3U file in play-log order (newest first,
  honouring `--days`, `--query` and `--limit`; a track played twice appears
  twice) and prints `Exported N tracks to <path>`; supports `--absolute`;
  `--dry-run` prints `Would export N tracks to <path>` without writing.
- Help text, README rows, tests and specs.

## Impact

- `cmd/music-tui/cli_args.go`, `cmd/music-tui/cli_stats.go`,
  `cmd/music-tui/main.go`, `README.md`, tests.
