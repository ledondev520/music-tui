## Context

`cmd/music-tui/cli_stats.go` builds `duplicateTrackGroup` from `library.DuplicateIdentity` and `library.QualityOf`; the TUI has no duplicate view. The TUI overlay pattern is `renderScrollableOverlayLazy(titleRows, viewLen, rowAt, hintRows, innerW)` with `overlayX` enum, a `Scope` in `keymap.go`, action handlers in a dedicated handler, and `i18n` keys in both languages.

## Decisions

- Add `library.DuplicateGroups(tracks []Track) []DuplicateGroup` (group with `Tracks` in library order and `BestIndex` pointing at the highest `QualityOf(format)`; groups sorted by lower-cased artist, album, title). CLI `collectDuplicateGroups` maps its result onto `duplicateTrackGroup`.
- Add `overlayDuplicates` and `overlayDuplicatesSearch` (like recent/top-played) to the overlay enum; add `scopeOverlayDuplicates` and `actionDuplicatesOpen` (`library.duplicate_report`, key `7`), `actionDuplicatesClose`, `actionDuplicatesPlaySel`, `actionDuplicatesQueueAppend`, `actionDuplicatesQueueInsert`, `actionDuplicatesSort`? — keep the action set minimal: close (`Esc`), play selected (`Enter`), queue append (`e`), insert next (`E`), search (`/`), nav actions, filter clear (`Esc` while filtering), plus display-only footer chips.
- Overlay state lives in a new embedded `DuplicatesState` (`dupGroups []library.DuplicateGroup`, `dupCursor int`, `duplicatesLoaded bool`, `dupFiltered []int`, `dupQuery string`). Opening loads groups from `a.tracks` synchronously (no DB query needed).
- Rows: group header line `N. <artist> · <album> · <title> (<count>)` with the best format highlighted, followed by one indented line per member (`FORMAT  path`), or a compact single line per group when narrow. Keep it simple: one row per group, title shows `artist · album · title`, right side shows `best format` + count; Enter plays best member.
- Footer chips: `Enter` play, `e` append, `Esc` close (display-only actions like top-played).
