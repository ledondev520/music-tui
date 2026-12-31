# Design: 命令行队列排序

## 关键决策

- **与 TUI 相同的缺失条目占位规则**：TUI 的 `queue.sort` 把缺失曲目留在原索引，其余条目按顺序填入剩余位置。命令行复用相同算法，保证对同一队列执行后 TUI 视图完全一致。
- **字段与比较器复用**：`--sort-playlist` 已有 `validSortByField` 与 store 侧比较（实现时查看 `runSortPlaylist` 内部调用的排序助手）。若排序助手在 `internal/store`，新增 `Store.SortQueue(field)` 或让 CLI 计算 ID 顺序后 `saveQueueIDs`；优先复用已有比较逻辑避免两套规则漂移。若 `internal/store` 没有按字段比较曲目的通用函数，则在 `internal/library` 放置共用比较器并让两处调用（本轮只要求 CLI 与 TUI 行为一致，实际实现以代码现状为准）。
- **`--sort-by` 配对规则扩展**：解析阶段 `sortQueueSet := flagProvided(fs, "sort-queue")`；校验 `--sort-by` 必须且只能与 `--sort-playlist` 或 `--sort-queue` 之一同用；`--sort-queue` 必须带 `--sort-by` 且字段合法。
- **输出文案**：`Sorted N queued tracks`，N 为仍在曲库中的条目数（与 TUI 排序的参照数一致），缺省队列 0。

## 备选方案

- 从 `--queue-move` 多次调用拼出排序：低效且无法处理缺失条目，放弃。
