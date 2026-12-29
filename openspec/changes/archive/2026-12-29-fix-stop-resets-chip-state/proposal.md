## Why

`global.media_stop`、顺序模式自然结束（`playbackEndedMsg`）与曲库重新扫描发现当前曲目被移除时，只清除了当前曲目、歌词和收藏状态，没有重置 8-bit 芯片状态，也没有推进世代号：

- 若 8-bit 转换或淡入淡出进行中，停止后旧结果仍以匹配的世代号到达 `Update`，`chip8DoneMsg` 会发起淡入淡出并在停止后重新播放旧曲目；
- `chipMode` 在停止后仍为 true，新播放的曲目不会继承（`playResultMsg` 里 `wasChipMode` 实际读取的是已失效状态，但状态栏在停止后仍显示 8-bit 标记）。

## What Changes

- 抽取 `App.resetChipState()`：递增 `chipGen` 并清空 `chipMode`/`chipBusy`/`chipConverting`。
- `playResultMsg` 改为调用它；`actionMediaStop`、`playbackEndedMsg`、`scanDoneMsg` 曲目被移除分支也调用它，保证停止后旧的 chip 消息被忽略且状态栏不再显示 8-bit 标记。
- 新增测试：停止/自然结束/曲目移除后 chip 状态清零且旧世代 chip 消息被忽略。
- 更新 `playback-control` 规格「媒体停止」，补充停止清除 8-bit 状态的场景。

## Capabilities

- `playback-control`：停止播放、自然结束或曲目被移除后，8-bit 芯片播放状态与在途转换结果被清除/忽略。

## Impact

- 文件：`internal/tui/actions_chip.go`、`internal/tui/update.go`、`internal/tui/keys.go`、`internal/tui/update_test.go`。
- 不受影响：正常切歌的 8-bit 延续逻辑、p2chip 缓存文件。
