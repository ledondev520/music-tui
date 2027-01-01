# Design: listening-stats-remove-playlog

- `undoPlayLog` 增加 `kind`（clear / remove）与 `trackID string`、`removed []store.PlayHistoryEntry`（被移除的行，保持加载顺序中的相对顺序）与 `index`（该曲目首行在清空前加载快照中的位置，用于恢复后保持原有位置）。清空快照仍保存整批 `rows`。
- 逐曲目移除动作 `removeListeningStatsTrackPlayLog()`：
  1. 取光标处最常播放曲目 ID；为空或日志中无该 ID 行时无操作。
  2. 保存 `undoPlayLog{kind: remove, trackID, removed, cursor, scroll, expiresAt}`。为校验「日志已变化」，同时记录剩余行数预期（`expected int`，即清空前的总行数减去被删行数）；撤销时用当前 `lsRows` 的计数与该预期比较（新增播放会导致不等）。
  3. 从 `lsRows` 过滤掉该 trackID 的行，`recomputeListeningStats()`，夹紧光标与滚动，状态栏显示 `playlog_removed`（`Removed %d plays of %s` / 已移除 %s 的 %d 条播放日志）。
  4. 返回调用 `st.RemovePlayLogTrack(trackID)` 的 `tea.Cmd`；持久化失败仅在状态栏显示错误（与既有浮层写库一致）。
- 撤销 `undoListeningStatsClear()` 改为按 `undo.kind` 分支：清空分支保持现状；移除分支在 `len(a.lsRows) == undo.expected` 校验通过后，把 `undo.removed` 按原始顺序与 `lsRows` 合并（以 `index` 为界插入，必要时按 `undo.removed` 各行的原始索引位置回插——简化：保存整批清空前快照 `rows`，撤销时直接把 `lsRows` 覆盖为快照并校验当前 `lsRows` 与「移除后快照」一致，即 `equalPlayLogRows(a.lsRows, undo.after)`），随后 `cmdRestorePlayLog(undo.closure)` 或对移除分支 `cmdRestorePlayLog(undo.removed)` 写回。
  - 采用「保存 before/after 全量快照」方案，避免索引合并细节：`undoPlayLog{kind, before []PlayHistoryEntry, after []PlayHistoryEntry, trackID, cursor, scroll, expiresAt}`。移除时 after 为内存删行后的快照；撤销校验 `equalPlayLogRows(a.lsRows, undo.after)`，恢复 `lsRows = before` 并 `cmdRestorePlayLog(undo.removedRows computed)`（移除分支只需重插被删行；清空分支写回 before）。
- 键位：在 `scopeOverlayListeningStats` 绑定 `x` 到 `listening_stats.remove_playlog`（组 groupObject，排序值 46 与各浮层 `x` 一致）；搜索输入作用域不解析该键。
- 备选方案：给 `store` 增加按 trackID 恢复的专用方法——不需要，`RestorePlayLog` 已按最旧在前插入被删行即可保持时间顺序。
- 文档：README 收听统计行补充 `x`；键位表通过 `go generate` 回填。
