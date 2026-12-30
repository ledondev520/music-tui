# Design

- 快照 `undoTopPlayed{entries []store.PlayStatEntry, cursor int, expiresAt time.Time}` 保存在 `TopPlayedState`；清空前拷贝 `tpEntries` 与真实光标，`expected` 为空列表。
- `Store.RestorePlayStats` 在单个事务内对每条记录 `DELETE` 后 `INSERT OR REPLACE` 回 `play_stats`（`track_id, play_count, last_played_at`），保持原计数与时间戳；不触碰 `play_history`。
- 有效性：超时、无快照或当前 `tpEntries` 非空 → 显示 `undo_expired` 且不写库；成功时恢复 `tpEntries`、重算过滤与光标、状态栏显示 `stats_restored`（"Restored N play statistics"/"已恢复 %d 条播放统计"）。
- 清空后若用户播放曲目（`recordPlayCmd` 会更新统计，浮层内存随后刷新），当前 `tpEntries` 非空或预期列表不匹配即失效；`like`/入队不改变统计，撤销仍可生效。
- 键位 `top_played.undo_clear` 绑定 `u`，仅 `overlay.top_played` 作用域；footer 槽位保持五槽不变。

## 验证

- store 测试：`RestorePlayStats` 往返（计数、时间、不触碰历史）。
- TUI 测试：清空后撤销恢复顺序/计数/时间并写库、超时、无快照、新播放后失效、过滤态、键位。
- 刷新 help goldens 与 README；全套门禁。
