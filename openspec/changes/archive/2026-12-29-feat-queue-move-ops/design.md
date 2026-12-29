## Context

队列是内存中的 `a.ids` 字符串切片，光标 `a.cursor`。浮层 footer 来自 `footerSlots[scopeOverlayQueue]`，空队列时只保留关闭提示。歌单内移动使用 `J`/`K`（`playlist.move_down`/`playlist.move_up`）。

## Decisions

- 新增 `actionQueueMoveDown`/`actionQueueMoveUp`（`queue.move_down`/`queue.move_up`），在 `scopeOverlayQueue` 绑定 `J`/`K`，与歌单移动键一致。
- 移动交换 `a.ids[cursor]` 与相邻项，并同步移动 `a.cursor` 跟随曲目，随后 `keepQueueCursorVisible`。
- footer：`footerSlots[scopeOverlayQueue]` 调整为 `{move, remove, clear, close}`；当队列长度 < 2 时隐藏移动提示（与空队列隐藏 remove/clear 的方式一致，在 `footerHints` 中按 `len(a.ids) < 2` 过滤）。
- 文案：label `hint_queue_move`（"Move"/"移动"），desc `action_move_track_down` 等可复用吗？队列上移/下移语义与歌单一致，直接复用 `hint_move_track` 作为 label 与 `action_move_track_down`/`action_move_track_up` 作为 desc。
- README 由 `go generate ./...` 更新。

## Risks

- `J`/`K` 在队列浮层此前无绑定，不与现有键冲突；`keymap_audit_test` 中 README 重复键检查会覆盖。

- golden 快照 `queue.golden` 的 footer 因新增 `J/K Move` 提示更新（fixture 队列有 2 项）。
