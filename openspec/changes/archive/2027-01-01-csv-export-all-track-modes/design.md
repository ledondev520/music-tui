# Design: csv-export-all-track-modes

- Helper `writeTrackList(outPath string, tracks []library.Track, absolute, csv bool, label string) error`
  in cli_common.go: csv → `writeTracksCSV(outPath, tracks)`; else
  `writeM3U(trackExporter{label: label, absolute: absolute}, outPath, tracks)`.
- Runners gain a `csv bool` parameter after `absolute` and replace their
  single `writeM3U` call with `writeTrackList(..., label)`:
  `runListTracks`, `runSearchExport`, `runHistory`, `runTopPlayed`,
  `runExportQueue`, `runListeningStatsExport`, `runDuplicateReportM3U`,
  `runPlayLogExport`. `runExportAllPlaylists` gains `csv bool`: extension
  `.csv` vs `.m3u`; unique path helper already takes the full path.
- Validation in cli_args.go: `csvSet` allowed when one of the export targets
  is set: `(exportPlaylistSet && exportOut != "")`, `(playlistTracksSet &&
  exportOut != "")`, `(listTracksSet && exportOut != "")`,
  `(searchProvided && exportOut != "")`, `(historySet && exportOut != "")`,
  `(topPlayedSet && exportOut != "")`, `exportQueueSet`,
  `exportAllSet`, `(listeningStatsExportSet && (listeningStatsSet ||
  listeningStatsJSONSet))`, `(duplicateReportM3USet && (duplicateReportSet ||
  duplicateReportJSONSet))`, `(playLogM3USet && (playLogSet || playLogJSONSet))`.
  `--absolute` + `--csv` still exit 2.
- `cliArgs.csvExport` passed through in main.go dispatch for each runner.
- Help text updated; README `--csv` row rewritten.
