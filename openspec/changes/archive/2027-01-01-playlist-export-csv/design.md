# Design: playlist-export-csv

- `writeTracksCSV(path string, tracks []library.Track) error` and
  `formatTracksCSV(tracks []library.Track) string` in `cmd/music-tui/cli_common.go`:
  header `artist,title,album,album_artist,year,track_number,genre,duration_ms,format,path`.
  Values: artist `cliTrackArtist(&tr)`, title `tr.DisplayTitle()`, album/album
  artist/genre `library.SanitizeDisplayText`, year int ("" when 0),
  track_number int ("" when 0), duration_ms `tr.Duration.Milliseconds()`,
  format `jsonTrackFormat(&tr)`, path `tr.Path`. `csvField(s)` quotes when s
  contains `,` `"` `\r` `\n`, doubling quotes.
- `runExportPlaylist` and `runPlaylistTracks` gain `csv bool`; when true and
  outPath != "" write CSV via `writeTracksCSV` (preview/dry-run messages
  unchanged: `Would export N tracks to <path>` / `Exported N tracks to <path>`).
  `--playlist-tracks --csv` without `--export-out`? Simplify: also require
  `--export-out`; the modifier is only meaningful for file export. So
  validation: `--csv` requires `--export-playlist` or `--playlist-tracks`
  together with `--export-out`.
- `--playlist-tracks` with `--export-out` already exports M3U via writeM3U;
  the csv flag routes to CSV instead. `--absolute` incompatible with `--csv`
  (exit 2 with message) since CSV paths are always the library paths.
