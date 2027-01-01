# Design: lyrics-offset-search

- `cliArgs.lyricsOffsetSearch string`; flag `--lyrics-offset-search <query>`
  with usage "set the lyrics offset for tracks matching a query and exit".
- `cli_lyrics.go` `runLyricsOffsetSearch(st, query string, offsetMs int64,
  dryRun bool, stdout, stderr io.Writer) int`: clamp offset to ±30000 ms like
  `runLyricsOffset`, call `matchLibraryTracks(st, query)`, and for each match
  (when not dry-run) `st.SetSetting(store.KeyLyricsOffsetPrefix+track.ID,
  strconv.FormatInt(offsetMs, 10))`; print the summary with `%+.1fs` format
  matching the single-track flag.
- `cli_args.go`: validation (non-empty query, `--offset-ms` required, conflict
  on `--lyrics-offset` combo or other modes via `modeCount`), `--dry-run`
  allow list, help line, conflict case and cliArgs return.
- `main.go` dispatch next to `cli.lyricsOffset`.
