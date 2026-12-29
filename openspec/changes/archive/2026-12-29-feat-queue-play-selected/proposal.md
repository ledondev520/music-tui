## Why

队列浮层支持移动、移除选中项，但不能直接播放选中项。播放器（如 cmus 队列、VLC 播放列表）允许在队列中回车立即播放所选曲目并跳过其前面的条目，方便用户在临时队列中直接选歌。当前在队列浮层按 `Enter` 无任何绑定。

## What Changes

- 新增动作 `queue.play_selected`，在队列浮层作用域绑定 `Enter`：播放当前光标选中的队列项，从队列中移除该项以及它之前的全部条目（与队列消费顺序一致——被播放的项同样不再留在队列中），队列光标夹紧到有效范围，关闭队列浮层。
- 选中项已不在曲库（缺失曲目）时不播放、不修改队列，给出 `queue_missing_track` 提示。
- 队列浮层 footer 在队列非空时加入 `Enter` 播放提示（队列为空或单项时按已有规则显示）。
- 新增中英文文案 `action_queue_play_selected` 与场景测试。

## Capabilities

- 修改 `playback-queue`：队列面板支持播放选中项。
- 修改 `keybinding-system`：最终键位映射与队列浮层 footer。

## Impact

- 代码：`internal/tui/keymap.go`、`internal/tui/i18n.go`、`internal/tui/queue.go`、`internal/tui/keymap_display.go`
- 文档：`README.md` 由 `go generate ./...` 重新生成
