# Proposal

## Why

`internal/tui` 覆盖率 54%，`actions_*`、`groups.go`、`actions_settings` 中多个行为函数（`clampVolume`、`cmdPlayPrev`、`cmdSeek`、`cmdRetroUp/Down`、`cycleLibraryView`、`enterGroup`/`exitDrilldown`、`jumpToPlayingGroup`、`syncSearchLibraryView`、`groupTitle/Subtitle`、`expandHome` 等）没有单测；这些逻辑与 `library-browsing`/`playback-control`/`audio-effects` 规格直接对应。

## What Changes

- 新增 `internal/tui/actions_unit_test.go`，覆盖上述纯状态/边界函数，不依赖真实音频设备。
- 不修改生产代码。

## Capabilities

无（仅补测试）。

## Impact

- 仅新增测试文件；无行为变化。
