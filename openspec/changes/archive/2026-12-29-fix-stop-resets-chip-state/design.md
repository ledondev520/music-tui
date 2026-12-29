## Context

chip 世代号 `chipGen` 目前只在 `playResultMsg` 切歌时递增，用于丢弃旧曲目的转换/淡入淡出结果。停止播放类路径清空 `currentTrack` 却不属于切歌消息。

## Decisions

- 在 `actions_chip.go` 中新增 `resetChipState()`：`chipGen++`、`chipMode=false`、`chipBusy=false`、`chipConverting=false`。
- `playResultMsg` 删除内联重置，改调用该函数；`actionMediaStop`（`keys.go`）与 `playbackEndedMsg`、`scanDoneMsg` 移除当前曲目分支调用它。
- 不清理 `chipPath`/`chipOrigin` 缓存：它们以 `chipOrigin == track.Path` 作为命中条件，保留不会影响其他曲目。
- 备选：在 `clearLyricsState` 中一并重置——该函数名与歌词耦合，语义不清；独立函数更明确。

## Risks / Trade-offs

- 无：停止后 `currentTrack` 为 nil，`cmdToggleChip` 本身也会拒绝启动新转换。
