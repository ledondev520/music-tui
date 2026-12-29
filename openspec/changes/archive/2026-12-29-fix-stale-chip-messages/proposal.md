## Why

`cmdToggleChip` 启动的 p2chip 转换与淡入淡出命令运行在后台 goroutine，完成后发送 `chip8DoneMsg` / `chipCrossfadeDoneMsg`。当前 `Update` 处理这两类消息时没有任何与当前曲目或转换批次的关联校验：

- 用户在 8-bit 转换进行中切歌（或切歌后又触发新曲目的转换）时，旧曲目的 `chip8DoneMsg` 到达后会覆盖 `chipPath`/`chipOrigin`、释放 `chipBusy`，并直接把播放器淡入淡出去播放旧曲目的 8-bit 版本，而 `currentTrack` 已是新曲目；
- 切歌后旧曲目的 `chipCrossfadeDoneMsg` 到达时也会错误地把新曲目的 `chipMode` 置为 true。

## What Changes

- `ChipState` 新增单调递增的世代号 `chipGen`；切歌（`playResultMsg` 重置 chip 状态时）递增它。
- `chip8DoneMsg` 与 `chipCrossfadeDoneMsg` 携带发起时捕获的 `gen`；`Update` 丢弃 `gen` 与当前 `chipGen` 不一致的过期消息（包括错误消息，避免旧曲目的失败提示/状态栏干扰新曲目）。
- `chip8DoneMsg` 触发的淡入淡出命令与 `chipCrossfadeDoneMsg` 同样携带该世代号。
- 新增测试：切歌后旧的转换完成消息与旧的淡入淡出完成消息均被忽略，不影响新的 chip 状态；匹配世代的消息仍正常生效。
- 更新 `audio-effects` 规格，补充过期转换结果处理场景。

## Capabilities

- `audio-effects`：切换曲目后，旧曲目在途的 8-bit 转换与淡入淡出结果不得影响新曲目的播放与状态。

## Impact

- 文件：`internal/tui/state.go`、`internal/tui/model.go`、`internal/tui/actions_chip.go`、`internal/tui/update.go`、`internal/tui/update_test.go`。
- 不受影响：p2chip 调用参数、缓存键、正常转换与淡入淡出流程。
