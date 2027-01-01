# Proposal: playlist-export-csv

## Why

Playlists can be exported only as M3U. Users who keep metadata in
spreadsheets/databases (Excel, Google Sheets, mp3tag exports) need a
tabular export with artist, title, album, duration and path. `beets ls -f`
and `mp3tag` custom exports show the expected shape: one header row plus
one row per track, RFC 4180 CSV with UTF-8 text.

## What Changes

- New modifier `--csv` used with `--export-playlist <name>`, `--import?`
  no; and `--playlist-tracks <name>` (requires `--export-out` for
  `--playlist-tracks`? no — `--playlist-tracks` prints text): simpler and
  consistent: `--export-playlist <name> --export-out <path> --csv` writes a
  CSV file instead of M3U and prints `Exported N tracks to <path>`;
  `--dry-run` prints the same preview. Also plain `--playlist-tracks <name>
  --csv` prints CSV to stdout (header + rows) instead of the tab lines, and
  `--listening-stats`? no.
- Columns (fixed order): `artist,title,album,album_artist,year,track_number,
  genre,duration_ms,format,path`. Fields containing a comma, double quote or
  newline are quoted with doubled quotes; other fields written verbatim.
  Sanitized display text for free-text fields; path verbatim.
- `--csv` is rejected (exit 2) unless paired with `--export-playlist <name>`
  (with `--export-out`) or `--playlist-tracks <name>` with `--export-out`?
  Keep minimal: allowed with `--export-playlist` (with `--export-out`) and
  `--playlist-tracks` (with `--export-out`); `--query`, `--sort-by`,
  `--limit` apply as today.
- Help text, README rows, tests and specs.

## Impact

- `internal/store` none (writer in cmd), `cmd/music-tui/cli_common.go`
  (CSV writer), `cli_playlist.go`, `cli_args.go`, `main.go`, `README.md`,
  tests.
