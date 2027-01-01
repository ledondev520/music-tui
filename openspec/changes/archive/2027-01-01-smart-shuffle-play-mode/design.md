# Design: smart-shuffle-play-mode

- `playModeWeighted` added before `playModeCount`.
- `weightedNextPos(curID string) int`: n := filteredLen; n == 0 → -1. For
  each visible pos i, id := filteredTrack(i).ID; w := 1 + a.trackPlayCount(id) + 3*isFavourite(id) (play count from `a.playCounts map[string]int`, populated lazily from `st.TopPlayedTracks(0)` via `weightedStatsLoadedMsg{counts, favs}`; favs from `a.favoriteSet` when ready). Exclude curID unless it is the only candidate (n == 1). Draw with `rand.Intn(total)` (math/rand, matching playModeRandom).
- Determinism for tests: `var weightedRandIntn = rand.Intn` overridable.
- `nextTrackPos()` gains `case playModeWeighted: nextPos = a.weightedNextPos(curID); if nextPos < 0 { nextPos = basePos }`.
- `nextUntriedCandidate()` weighted branch: loop over `weightedOrder(failedID)` — repeated draws skipping tried IDs, or simpler: weight-based order via successive selection without replacement; bounded attempts fall back to linear scan.
- `iconPlayMode(playModeWeighted)`: nerd "󰈊", ascii "⚖"? icon(nerd, unicode, plain) pattern: icon("󰈊", "※", "~") — keep plain distinct "w".
- i18n `mode_weighted` ("Weighted" / "加权随机"). Update `TestModeStatuses`/icon map tests to include the new mode.
- When `playModeChangedMsg` switches to weighted, fire `a.cmdLoadPlayCounts()` (async) that fills `a.playCounts`; favourites already available via `a.favoriteIDs` when loaded.
- Persistence: `KeyPlayMode` stores int; clampPlayMode already range-checks.
