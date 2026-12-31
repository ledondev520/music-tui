## Context

Round 503–505 added the `8` listening-statistics overlay with in-memory play-log snapshots (`lsRows`, `lsTracks`, `lsQuery`). `cmdExportTracks(name, tracks)` in `internal/tui/actions_playlist.go` writes `<data dir>/exports/<name>.m3u` and reports `Exported to <path>` / `Export failed: <reason>` through `playlistExportedMsg`.

## Decisions

- Add `store.ListeningStatsTracks(rows []PlayHistoryEntry, tracks []library.Track, query string) []library.Track`: filters like the aggregate (library search semantics), counts plays per track, and sorts by plays desc, then sanitized title asc, then ID asc; only tracks still present in the library are returned.
- New action `actionListeningStatsExport` (`listening_stats.export_m3u`) bound to `w` with label `hint_playlist_export`, description `action_listening_stats_export`, rank 39 in `scopeOverlayListeningStats`; footer slots unchanged (play, queue append, close).
- Handler calls `a.cmdExportTracks(T("listening_title"), tracks)` computed from the loaded snapshot with `a.lsQuery`. With no played tracks the export writes a header-only file, matching the queue overlay's empty export.
- ARCHITECTURE.md: extend the state table with `RecentState`, `TopPlayedState`, `DuplicatesState`, `ListeningStatsState` rows and a note that overlay snapshots live in their embedded state group and are dropped on close.

## Risks

- The new binding changes the generated README key table and possibly help fixtures; regenerate both.
