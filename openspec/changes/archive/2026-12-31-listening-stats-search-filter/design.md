## Context

Round 503 added the `8` listening-statistics overlay; it loads `Store.ListeningStats("", 0)` once. `Store.ListeningStats` reads `PlayLogRows` and `AllTracks` and aggregates by UTC date with optional query.

## Decisions

- Extract `AggregateListeningStats(rows []PlayHistoryEntry, tracks []library.Track, query string, limit int) ListeningStats` in `internal/store/listening_stats.go`; `Store.ListeningStats` loads rows/tracks then delegates.
- `listeningStatsLoadedMsg` carries the raw rows and tracks; the App keeps them in `ListeningStatsState` (`lsRows`, `lsTracks`, `lsQuery`) and recomputes `lsStats` in memory on every filter change, so typing stays synchronous like the other overlay searches. Raw data is dropped when the overlay closes.
- State additions: `lsQuery string` and `lsFiltered` derived by recompute; cursor resets to 0 on filter change and clamps.
- `overlayListeningStatsSearch` behaves like the duplicates search overlay: the shared input replaces the title row with the search prompt + input footer; `Esc` in input cancels and clears; `Esc` in the overlay clears a visible filter before closing.
- Empty states: no filter + zero plays → existing `listening_empty`; filter with zero plays → `no_search_results` + clear hint chip; zero top tracks hides play/queue footer chips.

## Risks

- Keep `AggregateListeningStats` behaviour identical to the previous method body; CLI tests pin the text/JSON output and store tests pin the aggregation.
