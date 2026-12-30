# Design

- `formatTimePair` clamps negative durations like `formatDuration`, writes
  `writeTwoDigits` for minutes/seconds with `:` and ` / ` separators into a
  stack `[32]byte` buffer and returns `string(buf[:n])` (one small allocation
  instead of three plus `Sprintf`).
- `formatVolumePercent` mirrors `volumePercent` + `fmt.Sprintf("%d%%")` and the
  above-unity `"100%+"` case using `writeTwoDigits`/manual digits.
- `trackRightColText` calls `writeDuration` directly after the format name.
