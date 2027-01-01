# 设计

## 决策

- **曲风比较器**：TUI 新增 `sortGenreCmp`（`SanitizeDisplayText` → `strings.ToLower`，缺失曲风排最后，其余字典序比较）；字段索引 6。CLI `compareHistoryTracks` 的 `genre` 分支使用同一规则，保证浮层与命令行一致。
- **循环顺序**：`recentSortGenre` / `topPlayedSortGenre` 紧跟 `*SortDuration` 之后、默认项之前，计数常量随之更新；`sortOrderLabel` 复用已有 `sort_genre` 文案（Genre / 曲风）。
- **补全候选**：`--sort-by` 与 `--sort-by-field` 候选列表按字母序插入 `genre`，同时修正此前 `--sort-by` 漏列 `genre` 的偏差（曲库/歌单/队列排序已接受该字段）。

## 备选方案

- 复用 `library.SortTracks`：浮层数据是并行切片/带统计条目且需稳定保持原顺序，直接沿用现有字段比较器 + 稳定排序更小改动。
- 把缺失曲风排最前：与曲库 `SortGenre` 及年份「缺失排最后」的既有约定不一致，放弃。

## 文档职责

- 行为契约：`openspec/specs/playback-history/spec.md`、`openspec/specs/cli-launcher/spec.md`。
- 用户文档：`README.md` 命令行 `--sort-by-field` 说明。
- 变更记录：`CHANGELOG.md`。
