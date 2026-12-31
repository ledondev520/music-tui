# Design: 排序循环回到默认时恢复原始顺序

## 关键决策

- **复用比较器 + 稳定排序**：`applyRecentSort` 默认分支使用 `slices.SortStableFunc` 按 `recentTimes[i].After(recentTimes[j])`（相等时比较 ID 顺序？保持原相对顺序即可）排序；`applyTopPlayedSort` 默认分支先比 `PlayCount` 降序，再比 `LastPlayedAt` 降序，相等时保持 `tpEntries` 原顺序。由于 `tpEntries` 从 `TopPlayedTracks` 加载时已按此顺序排列，直接稳定排序即可复原。
- **`recentTimes` 与 `recentTracks` 对齐**：默认分支必须像其他字段一样并行重排 `recentTimes`。现有 `applyRecentSort` 在重排前按 `idx` 构造 tracks/times，默认分支需要同时按时间排序 `idx`，保持并行切片对齐逻辑一致（抽一个共享的 reorder 小函数或扩展 `field` 判别）。
- **规格澄清**：现有规格已要求循环包含默认项；补一条 scenario 明确回到默认时恢复原始顺序，无需改变要求正文（用 MODIFIED requirement 加 scenario）。

## 备选方案

- 由 `handleRecentSort` 在循环回默认时重新加载历史：多一次数据库查询且丢失过滤/光标语义，放弃。
