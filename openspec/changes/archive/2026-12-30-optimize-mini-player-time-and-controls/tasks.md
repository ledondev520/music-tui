## 1. Implementation

- [x] 1.1 Add `writeDuration` and `formatTimePair` helpers.
- [x] 1.2 Use `formatTimePair` in mini player, mini lyrics and fullscreen player.
- [x] 1.3 Replace `fmt.Sprintf("%d%%")` in the mini player controls.
- [x] 1.4 Write duration directly in `trackRightColText`.

## 2. Verification

- [x] 2.1 Add unit tests for `formatTimePair`, `formatVolumePercent` and `trackRightColText` equivalence.
- [x] 2.2 Golden snapshots unchanged; full gate suite; benchmark comparison.
