# Design

- 快照 `undoRecent{kind (clear|remove), entries []recentSnapshotEntry{TrackID, PlayedAt}, cursor int, expiresAt time.Time}` 保存在 `RecentState`；清空保存全部条目（ID 与时间戳），移除保存单条被移除条目及其真实索引。
- 恢复通过新 store 方法 `RestorePlayHistory(entries []PlayHistoryEntry) error` 在一个事务内删除现有可能冲突的 `play_history` 行并按时间戳重新插入（`INSERT OR REPLACE`），以保留原始 `played_at`，从而恢复排序与相对时间显示；`track_stats` 不受影响。
- 有效性检查：超时、无快照、或当前历史条目的 ID 序列与快照预期不一致（清空后必须为空；移除后必须等于移除后的列表）→ 不写库并提示 `undo_expired`。
- 键位 `replay.undo` 绑定 `u`，仅 `overlay.recent` 作用域；footer 槽位保持五槽（播放/入队/移除/清空/关闭）不变，撤销提示与帮助列出。
- 成功撤销后状态栏显示 `recent_restored`（"Restored N history entries"/"已恢复 %d 条历史记录"）或 `undo_restored`（单条曲目标题）。

## 验证

- store 测试：`RestorePlayHistory` 往返与排序保持。
- TUI 测试：清空撤销、移除撤销原位与时间戳、超时、再次操作覆盖、过滤态、新播放使快照失效、键位。
- 刷新帮助 goldens 与 README；全套门禁。
