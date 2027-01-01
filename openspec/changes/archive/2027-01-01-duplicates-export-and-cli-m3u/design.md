# Design: duplicates-export-and-cli-m3u

- CLI: `cliArgs.duplicateReportM3U string`. Validation: non-empty path when
  provided, requires `--duplicate-report` or `--duplicate-report-json`
  (else exit 2). `--absolute` allow-list extended to
  `(duplicateReportSet || duplicateReportJSONSet) && duplicateReportM3USet`.
  `--dry-run` allow-list extended to `!(duplicateReportM3USet && !(duplicateReportSet || duplicateReportJSONSet))`
  (the flag alone is already rejected by validation, so dry-run is accepted
  only with a valid mode). README/help list the flag after
  `--duplicate-report-json`.
- Implementation: `runDuplicateReportM3U(st, outPath, query string, limit int, absolute, dryRun bool, stdout, stderr)`:
  reads `collectDuplicateGroups(st)`, applies `filterDuplicateGroups` and
  `applyLimitGroups`, collects `g.Tracks[g.BestIndex]` for every group,
  then dry-run prints `Would export N tracks to <path>` or writes via
  `writeM3U(trackExporter{label: "duplicate report", absolute: absolute}, outPath, best)`
  and prints `Exported N tracks to <path>`. Called from `main.go` before the
  plain duplicate report branches when `cli.duplicateReportM3U != ""`.
- TUI: `actionDuplicatesExportM3U ActionID = "duplicates.export_m3u"`,
  key `w`, label `hint_playlist_export`, desc `action_duplicates_export_m3u`,
  group `groupObject`, rank 39, scope `scopeOverlayDuplicates` only. Handler
  builds best tracks for displayed rows (filtered when active) and calls
  `a.cmdExportTracks(T("duplicates_title"), tracks)`; empty report writes a
  header-only M3U. i18n: `action_duplicates_export_m3u` EN "Export duplicate
  report to M3U" / ZH "导出重复报告为 M3U".
