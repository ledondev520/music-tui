## Why

`playback-control` 规格要求选中的曲目无法打开/解码时「之前正在播放的曲目不受影响」，但 `internal/audio/player.go` 的 `playAt` 先调用 `p.stopCurrent()`（停止并清空当前流）再打开新流；当 `src.Open` 失败时，之前正在播放的曲目已经被停止且其流被关闭，实际行为与规格不符。

## What Changes

- 调整 `playAt` 顺序：先打开并定位新流，成功后再停止当前流并切换；打开失败时直接返回错误，不触碰当前播放状态和流。
- 新增 `internal/audio` 测试：在播放态（手工构造 streamer 状态）调用打开失败的 `PlaySource` 后，播放状态仍为 `StatePlaying` 且流指针不变。
- 更新 `playback-control` 规格「播放与暂停」的「播放失败」场景描述，明确状态与音频流保持不变。

## Capabilities

- `playback-control`：打开/解码失败的新曲目不得中断当前正在播放的曲目。

## Impact

- 文件：`internal/audio/player.go`、`internal/audio/player_state_test.go`。
- 不受影响：成功播放路径的切换语义、淡入淡出逻辑。
