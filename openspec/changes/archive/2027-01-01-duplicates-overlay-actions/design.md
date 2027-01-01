## Context

`DuplicatesState` holds `dupGroups []library.DuplicateGroup` (each with `BestIndex`). `handleDuplicatesAction` handles play/queue/close/search; `likeTarget()` / `infoTarget()` in `keys.go` resolve queue/recent/top-played/listening-stats but not duplicates.

## Decisions

- Add `duplicatesCursorTrack()`: returns the library track for the selected group's best member when it still exists, else nil.
- Wire it into `likeTarget()` and `infoTarget()` for `overlayDuplicates` and `overlayDuplicatesSearch`.
- Bind in `scopeOverlayDuplicates`: `a` → `actionAddToPlaylist`, `i` → `actionTrackInfo`, `L` → `actionLike`, `c` → `actionJumpPlaying`. `actionLike`/`actionTrackInfo` are handled by `globalAction`; extend its missing-target guard so `i` in the search scope does not open an empty info overlay.
- `handleDuplicatesAction`: `actionAddToPlaylist` calls `openAddToPlaylistOverlay([]string{id})` when the track still exists; `actionJumpPlaying` scans displayed rows (through the filter) for a group containing `a.currentTrack.ID`, selects the first match and scrolls; otherwise sets `no_track_selected` / `track_not_in_list`.
- `handleDuplicatesSearchAction`: `Enter` in the filter input plays the selected group's best member (`actionSearchPlay` → `actionDuplicatesPlaySel`); the other new actions resolve only in the overlay scope (like/info targets still resolve the filtered cursor track).

## Risks

- The new bindings change the generated README key table; regenerate it. Help fixtures may change if the overlay help rows change (verified by the golden tests).
