## Context

`play_log` was added in migration 10 (round 502) and written by `RecordPlayAt`. `ClearHistory` deletes `play_history` only; `ClearPlayStats` deletes `track_stats` only. Tests pin that clearing history keeps the play log.

## Decisions

- `PlayLogCount()` runs `SELECT COUNT(*) FROM play_log`; returns 0 when the table is missing (pre-migration databases cannot exist after Open runs migrations, but keep the error tolerant check like HistoryCount does not).
- `ClearPlayLog()` runs `DELETE FROM play_log` and returns the driver-reported rows affected count.
- `runClearPlayLog(st, dryRun, stdout, stderr)`: counts, prints `Would clear N play-log entries` on dry-run, else clears and prints `Cleared N play-log entries`. Errors print `music-tui: clear play log: <err>` and exit 1.
- `cli_args.go`: `clearPlayLog := fs.Bool("clear-play-log", ...)`, help line under History & stats after `--clear-stats`, `clearPlayLogSet := *clearPlayLog`, add to `modeCount` slice, conflict case, `--dry-run` allow condition, `cliArgs.clearPlayLog` field and return.
- `main.go`: dispatch after `cli.clearStats`.

## Risks

- Minimal; clearing the log intentionally resets listening statistics to empty.
