# Proposal: csv-export-all-track-modes

## Why

`--csv` currently works only for `--export-playlist` and `--playlist-tracks`.
Every other mode that writes an M3U through `--export-out` (or its own M3U
path flag) — `--list-tracks`, `--search`, `--history`, `--top-played`,
`--export-queue`, `--export-all-playlists`, `--listening-stats-export`,
`--duplicate-report-m3u` and `--play-log-m3u` — still produces M3U only, so
spreadsheet exports are limited to playlists. Extending `--csv` to all of
them makes one tabular format available consistently.

## What Changes

- `--csv` becomes a general modifier for every track-list export:
  - with `--list-tracks --export-out <path>`, `--search <q> --export-out
    <path>`, `--history --export-out <path>`, `--top-played --export-out
    <path>`, `--export-queue <path>`: writes CSV instead of M3U.
  - with `--export-all-playlists`: writes `<name>.csv` files instead of
    `.m3u` (printout unchanged: `Exported N playlists to <dir>`).
  - with `--listening-stats --listening-stats-export <path>`,
    `--duplicate-report --duplicate-report-m3u <path>` and `--play-log
    --play-log-m3u <path>`: writes CSV to that path.
- `--csv` still requires one of those export targets (else exit 2) and is
  rejected with `--absolute` (exit 2).
- Same RFC 4180 column layout as playlist CSV (`tracksCSVHeader`).

## Impact

- `cmd/music-tui/cli_common.go`, `cli_library.go`, `cli_history.go`,
  `cli_queue.go`, `cli_stats.go`, `cli_playlist.go`, `cli_args.go`,
  `main.go`, README rows, tests and specs.
