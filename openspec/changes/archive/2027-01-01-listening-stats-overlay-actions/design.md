## Context

`likeTarget()` and `infoTarget()` in `internal/tui/keys.go` map the active overlay to its cursor track for queue/recent/top-played; the listening-statistics overlay was added later with its own cursor over `lsStats.TopTracks`.

## Decisions

- Add `listeningStatsCursorTrack() *library.Track` resolving `listeningStatsTopAt(lsCursor)` against the library; wire it into `likeTarget()` and `infoTarget()` for `overlayListeningStats` and `overlayListeningStatsSearch`.
- Bindings in `scopeOverlayListeningStats`: `a` → `actionAddToPlaylist` (rank 53), `L` → `actionLike` (51), `i` → `actionTrackInfo` (52), `c` → `actionJumpPlaying` (66). `actionTrackInfo` / `actionLike` are handled by `globalAction`; extend its missing-target guard to treat the listening-statistics overlay like the other list overlays so `i` on a vanished track does not open an empty info overlay.
- `handleListeningStatsAction`: `actionAddToPlaylist` opens `openAddToPlaylistOverlay([]string{id})` when the track still exists; `actionJumpPlaying` scans the top list for `a.currentTrack.ID`, moves the cursor and scrolls, otherwise sets `no_track_selected` / `track_not_in_list` status like top-played.
- Search-scope handler forwards `actionAddToPlaylist` to the overlay handler; like/info/jump are not bound inside the text input.

## Risks

- Adding global bindings changes the generated README key table and golden help fixtures; regenerate both.
