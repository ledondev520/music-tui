## Why

`audio.Player.CrossfadeToSource` 在淡出当前曲目后先 `stopCurrent()` 再打开新流；若新流打开失败（例如转换产物缺失、文件被删），当前播放已被停止、音频流被关闭，而调用方 `actions_chip.go`/`update.go` 忽略了错误，导致界面仍显示旧曲目「播放中」但实际已无声，`chipBusy` 也被错误释放/状态不一致。

## What Changes

- `CrossfadeToSource` 先打开并定位新流，成功后再淡出并切换；打开失败直接返回错误，当前播放、音量与状态保持不变。
- 调用方检查 `CrossfadeTo` 返回值：
  - 开启 8-bit 的缓存命中 / 转换完成路径失败时，返回 `chip8DoneMsg{gen, err}` 或等价失败消息，由 `Update` 释放 `chipBusy` 并在状态栏显示本地化错误（`chip_convert_failed`）；
  - 切回原曲路径失败时同样释放 busy 并显示错误，保持 `chipMode` 不变。
- 新增测试：打开失败时 `CrossfadeToSource` 不改变当前播放状态与流；chip 淡入淡出失败路径释放 busy 并给出错误状态。
- 更新 `audio-effects` 规格「8-bit 转换失败处理」，补充切换失败不中断原曲播放的场景。

## Capabilities

- `audio-effects`：8-bit 淡入淡出切换失败时释放忙碌状态、提示错误并保持原曲继续播放。

## Impact

- 文件：`internal/audio/player.go`、`internal/tui/actions_chip.go`、`internal/tui/update.go`、`internal/audio/player_state_test.go`、`internal/tui/update_test.go`。
- 不受影响：成功路径的淡出淡入时长、缓存键、p2chip 参数。
