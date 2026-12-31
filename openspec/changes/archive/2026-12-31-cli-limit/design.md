# Design: 历史与最常播放命令行支持 --limit

## 关键决策

- **解析校验**：`limitSet := flagProvided(fs, "limit")`；未搭配四种模式之一时退出 2；值 `<= 0` 时退出 2 并提示 `--limit must be a positive number`。`--limit` 不计入 `modeCount`（修饰旗标），与 `--sort-by-field` 同类。
- **截断位置**：在排序之后、输出/导出之前截断。`runHistory(st, outPath, sortField, limit, stdout, stderr)`：`entries = entries[:min(limit,len)]`；导出 M3U 与文本同样截断。`runHistoryJSON(st, sortField, limit, ...)` 同步。
- **默认值**：`limit <= 0` 表示未限制（保留现有存储上限）。存储层 `RecentTrackEntries(0)` 返回 ≤200、`TopPlayedTracks(0)` 返回 ≤50，因此截断上限自然不超过它们。
- **帮助文案**：`--limit <n>                      limit --history / --top-played output to the first n entries`。

## 备选方案

- 复用 `--history` 的 `--export-out` 语义：不冲突，二者可组合，先排序再截断再导出。
