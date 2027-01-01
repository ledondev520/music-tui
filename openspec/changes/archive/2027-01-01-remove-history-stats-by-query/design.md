# Design: remove-history-stats-by-query

- `cliArgs`: repeatable `removeHistorySearch`, `removeStatsSearch`,
  `removePlayLogSearch` string list flags.
- `cli_history.go`: add `resolveTrackIDsFromPaths(st, paths) map[string]struct{}`
  for the path-based flags and `resolveTrackIDsFromQueries(st, queries) (map[string]struct{}, error)`
  using `matchLibraryTracks`.  Extend `runRemoveHistory`, `runRemoveStats` and
  `runRemovePlayLog` to accept a query slice and union both ID sets before
  computing their existing matched lists and counts.
- `cli_args.go`: flags validated non-empty per entry; `--dry-run` allow list,
  `modeCount`, conflict cases, `--help` lines, and cliArgs return updated.
  Combined flags in the same family (`--remove-history` with
  `--remove-history-search`) remain one mode (same parenthetical slot in
  `modeCount`).
- `main.go` passes the new slices to the three run functions.
- README command-line table rows and CHANGELOG updated; new test file
  `cmd/music-tui/main_remove_search_test.go`.
