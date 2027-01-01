# Design: listening-stats-clear-playlog-undo

- 撤销快照复用 `undoRecent` 的模式：在 `ListeningStatsState` 新增 `undoPlayLog *undoPlayLog`，字段为 `rows []store.PlayHistoryEntry`（清空前的原始行，保持加载顺序）、`cursor int`、`scroll int`、`expiresAt time.Time` 以及 `expectedCount int`（清空后应为 0 的校验值）。
- 撤销有效性校验：`undoPlayLog != nil`、`time.Now().Before(expiresAt)` 且当前 `len(a.lsRows) == 0`（若清空后有新播放行进入加载快照则失效）。失效时清空快照并显示 `undo_expired`。
- 清空入口：`C` 在浮层作用域解析为 `listening_stats.clear_playlog`；动作只在 `len(a.lsRows) > 0` 时生效，保存快照、将 `lsRows` 置空后重算（`recomputeListeningStats()`），把光标/滚动重置到 0，状态栏显示 `playlog_cleared`。持久化通过 `cmdClearPlayLog()` 调用 `st.ClearPlayLog()` 的 tea.Cmd 完成，不在 Update 里直接写库。
- 撤销入口：`u` 解析为 `listening_stats.undo_clear`；恢复 `lsRows = undo.rows`、重算统计、恢复 `lsCursor` 与 `ovlScrollRow`，调用 `cmdRestorePlayLog(rows)` 写回数据库（`store.RestorePlayLog` 单事务按最旧在前插入，保留时间戳，零时间戳保持 0）。状态栏显示 `playlog_restored`（含恢复条数）。
- 注意与最近播放的 `undo_recent` 不冲突：两者是不同状态字段，作用域互斥。
- 备选方案：直接在清空时用 `RestorePlayLog` 把整批行重新插入自动生成 ID —— 无需保留原 ID，因为播放日志的显示顺序依赖 `(played_at DESC, id DESC)`，按最旧在前重插可保持相同的时间顺序与并列顺序。
- 文档：README 收听统计行补充 `C`/`u` 说明，键位表由 `go generate` 回填。
