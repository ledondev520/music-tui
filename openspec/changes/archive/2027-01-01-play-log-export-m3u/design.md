# Design: play-log-export-m3u

- `cliArgs.playLogM3U string`. Validation mirrors `--listening-stats-export`:
  non-empty path, requires `--play-log` or `--play-log-json`.
  `--absolute` allow-list extended with `((playLogSet || playLogJSONSet) && playLogM3USet)`.
  `--dry-run` allow-list extended with `(!playLogM3USet || (!playLogSet && !playLogJSONSet))`.
- `runPlayLogExport(st, outPath, query string, limit, days int, absolute, dryRun bool, stdout, stderr)`:
  uses `playLogEntries(st, query, limit, days)`, collects `e.Track` in order
  (repetitions kept), prints preview or calls `writeM3U(trackExporter{label:
  "play log", absolute: absolute}, outPath, tracks)` and prints `Exported N tracks to <path>`.
- `main.go` dispatches `cli.playLogM3U != "" && (cli.playLog || cli.playLogJSON)`
  before the plain play-log branches.
- Export file example: two plays of A newest-first yield two EXTINF+path pairs.
  `--limit`/`--query`/`--days` apply because they run inside `playLogEntries`.
