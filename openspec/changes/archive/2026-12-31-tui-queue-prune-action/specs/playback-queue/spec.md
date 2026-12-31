## ADDED Requirements

### Requirement: 队列移除缺失条目

队列浮层作用域（overlay.queue）的 `queue.prune`（`X`）SHALL 移除持久化队列中所有已不在曲库的条目，保留仍在曲库条目的相对顺序；清空队列筛选并把光标夹紧到有效范围，显示含移除数量的本地化状态提示；结果 SHALL 持久化并在重启后保持。队列中没有缺失条目时 SHALL 为静默 no-op（不修改队列、不覆盖既有撤销快照、不显示提示）。移除 SHALL 纳入 5 秒撤销窗口，`queue.undo_clear`（`u`）恢复完整队列与光标；过期或队列在移除后又被修改时撤销 SHALL 提示已过期且不改变队列。

#### Scenario: 移除缺失条目

- **WHEN** 队列为 [t1, ghost, t2, ghost2]，用户在队列浮层按 `X`
- **THEN** 队列变为 [t1, t2]，光标位于有效范围内，状态提示 `Removed 2 missing tracks from the queue`（中文 `已移除 2 条缺失队列曲目`）

#### Scenario: 撤销移除

- **WHEN** 移除后 5 秒内用户按 `u`
- **THEN** 队列恢复为 [t1, ghost, t2, ghost2] 且光标回到移除前位置

#### Scenario: 无缺失条目

- **WHEN** 队列中所有 ID 都在曲库，用户按 `X`
- **THEN** 队列、撤销快照与状态消息均不变
