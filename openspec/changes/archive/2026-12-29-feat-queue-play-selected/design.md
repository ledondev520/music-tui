## Context

队列浮层作用域 `scopeOverlayQueue` 目前绑定 `Esc`（关闭）、`x`（移除）、`C`（清空）、`J`/`K`（移动）。`Enter` 在该作用域未绑定（modal 作用域下全局 `playback.play` 不允许透传）。`a.ids` 是队列顺序，`a.cursor` 是队列光标。

## Decisions

- 新增 `actionQueuePlaySelected`（`queue.play_selected`），label `action_queue_play`，desc `action_queue_play_selected`，在 `scopeOverlayQueue` 绑定 `{"enter"}`。
- 动作函数 `playSelectedQueueItem()`：校验 `cursor` 有效；用 `a.findTrackByID(id)` 确认曲目仍在曲库，缺失则设置 `statusMsg = T("queue_missing_track")` 并返回 nil；否则移除 `ids[0..cursor]`（`ids = ids[cursor+1:]`）、`clampQueueCursor`、`keepQueueCursorVisible`、`closeOverlay()`，返回 `cmdPlayTrackByID(id)`。
- footer 槽位：空队列 `{close}`；单/多项队列追加 `actionQueuePlaySelected` 在首位（与入队语义一致：播放选中），前后顺序 `{play_selected, move_down, remove, clear, close}`（单项时不含 move）。
- 文案键：`hint_queue_play` ("Play"/"播放") 作为 label，`action_queue_play_selected` ("Play selected queued track"/"播放队列选中的曲目") 作为 desc，补齐中英文。
- golden `queue.golden` 与 README 由测试更新/ `go generate ./...` 生成。

## Risks

- 缺失曲目时 `findTrackByID` 返回 nil 的既有语义用于队列浮层渲染（"(missing track)"），沿用。
- `Enter` 在队列浮层此前无绑定，不与现有键冲突。

- golden `queue.golden` 的 footer 因新增 `Enter Play` 提示更新（fixture 队列有 2 项）。
