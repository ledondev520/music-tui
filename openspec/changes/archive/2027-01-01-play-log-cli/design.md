# Design: play-log-cli

- `store.PlayLogTrackEntries(rows []PlayHistoryEntry, tracks []library.Track) []PlayLogTrackEntry`
  with `PlayLogTrackEntry{TrackID, Track, PlayedAt}`: keeps input row order
  (newest first), skips rows whose track ID is absent from tracks.
- `runPlayLog(st, query string, limit, days int, stdout, stderr)` and
  `runPlayLogJSON(st, query string, limit, days int, stdout, stderr)`:
  rows from `loadListeningStatsRows(st, days)` (uses `listeningStatsClock`
  + `store.FilterPlayLogDays`), join with `st.AllTracks()`, filter by
  `filterTracksByQuery([]library.Track{tr}, query)` semantics, apply limit,
  print.
- `cli_args.go`: new bool fields `playLog`, `playLogJSON`; flags
  `--play-log`, `--play-log-json`; add `playLogSet`, `playLogJSONSet` to
  modeCount list (conflict switch messages), to `--days`, `--query`,
  `--limit` allowed sets; help lines in Library group.
- `main.go`: dispatch before `cli.listeningStats`.
