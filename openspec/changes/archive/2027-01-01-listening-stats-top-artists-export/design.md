## Context

`store.ListeningStatsTracks(rows, tracks, query)` (round 506) orders all played tracks by plays desc, title asc, ID asc and powers the TUI `w` export. Round 513 added `ListeningStats.TopArtists`. `--listening-stats` takes `--query` and `--limit` modifiers; `--export-out` is precedent for a path modifier that is not a mode of its own.

## Decisions

- `store.ListeningStatsArtistTracks(rows, tracks, query) []library.Track`: counts plays per track over matching rows; ranks artists exactly like `TopArtists` (top 5); emits each ranked artist's played tracks ordered by track plays desc, Title asc, ID asc; artists with no live tracks are skipped. Ordering across artists follows the ranking.
- CLI: `statsExport := fs.String("listening-stats-export", "", ...)`, `flagProvided(fs, "listening-stats-export")` must be paired with `--listening-stats` or `--listening-stats-json` (otherwise exit 2 with a clear message); it is NOT in `modeCount`, and `--dry-run` accepts it as a supported write mode. When set, `runListeningStats` / `runListeningStatsJSON` first build the stats and write the M3U:
  - `--listening-stats-export <path>` with `--listening-stats`: write `store.ListeningStatsTracks(rows, tracks, query)` to `<path>` (plain M3U via `library.WriteM3U`), print `Exported N tracks to <path>`, then print the statistics text? No — keep stdout single-purpose: when `--listening-stats-export` is set the command ONLY writes the M3U and prints the export line (like `--export-playlist` with `--export-out`), with `--dry-run` printing `Would export N tracks to <path>`.
- TUI: `actionListeningStatsExportArtists ActionID = "listening_stats.export_artists_m3u"`, key `W`, label `hint_playlist_export`, desc `action_listening_stats_export_artists`; handler calls `store.ListeningStatsArtistTracks(a.lsRows, a.lsTracks, a.lsQuery)` and `a.cmdExportTracks(T("listening_artists_export_name"), tracks)`.

## Risks

- The new binding changes the generated README key table; regenerate it. Help fixtures only change if help rows change (they do not; help renders registry rows dynamically — goldens may change and are regenerated with -update-golden if needed).
