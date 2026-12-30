## 1. 核心逻辑

- [x] 1.1 `state.go`: `undoQueueClear` 与 `QueueState.undoClear`；`queue.go`: `actionQueueClear` 记录快照与清空提示、`actionQueueUndoClear` 恢复/过期/空记录处理；`popPlayableQueueID` 与 `playSelectedQueueItem` 清除撤销记录。
- [x] 1.2 `keymap.go`: `actionQueueUndoClear` 绑定 `u`（scopeOverlayQueue）；`i18n.go`: 中英文案。

## 2. 测试与文档

- [x] 2.1 `queue_undo_test.go`: 清空后可撤销、超时、非空队列过期、空记录提示、过滤态清空后撤销恢复完整顺序、关闭重开浮层仍可撤销、移动/入队后撤销过期、播放清空撤销、键位解析与帮助。
- [x] 2.2 刷新 golden 与 README 键位表；CHANGELOG；全套门禁；规格归档。
