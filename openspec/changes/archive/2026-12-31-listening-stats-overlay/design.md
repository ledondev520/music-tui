## Context

Round 502 added the append-only `play_log` table and CLI `--listening-stats[-json]`. The aggregation currently lives in `cmd/music-tui/cli_stats.go` (`computeListeningStats`), which the TUI cannot import. The TUI overlay pattern is `renderScrollableOverlayLazy(titleRows, total, rowAt, hintRows, innerW)` with an `overlayX` enum value, a `Scope` in `keymap.go`, an embedded state struct in `state.go`, an action handler in the owning file, and i18n keys in both maps.

## Decisions

- Add `Store.ListeningStats(query string, limit int) (ListeningStats, error)` in `internal/store/listening_stats.go` with the existing semantics: UTC day buckets from `PlayLogRows`, newest day first, top 5 tracks by plays desc then title asc then ID, artist from Artist else AlbumArtist (SANITIZED, empty when neither), title via `DisplayTitle()`. `limit > 0` truncates `Days` only.
- Keep the CLI types as aliases of the store types (`listeningStatsDay`, `listeningStatsTopTrack`, `listeningStatsResult`) so text/JSON output and tests are unchanged.
- TUI: `overlayListeningStats`, `scopeOverlayListeningStats`, actions `library.listening_stats` (`8`), `listening_stats.close` (`Esc`), `listening_stats.play_selected` (`Enter`), `listening_stats.queue_append` (`e`), `listening_stats.queue_insert_next` (`E`); nav actions gain the scope. Opening dispatches `cmdLoadListeningStats` → `listeningStatsLoadedMsg`.
- State: embedded `ListeningStatsState { lsStats store.ListeningStats; lsLoaded bool; lsCursor int }`. The cursor selects among top tracks; days are informational rows. `PgUp`/`PgDn` scroll the viewport for long day lists; cursor moves keep the top-track row visible.
- Rendering: reused overlay title row (`listening_title`), summary rows (Total plays / Total time / Busiest day), `By day` section with aligned `date  N  H:MM:SS` rows, `Top tracks` section with numbered `Title · Artist` rows and right-aligned `N plays`; selected top row highlighted like other overlays (Ascii emits no SGR). Empty log renders only the localized empty message.
- Footer slots: play, queue append, close; empty log keeps only close.

## Risks

- Store package now owns user-facing aggregation; CLI tests pin the exact text and JSON output, and new store tests pin aggregation.
- Golden help fixtures change because the global binding `8` is listed in the help overlay.
