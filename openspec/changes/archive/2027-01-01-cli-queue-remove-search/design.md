## Context

`runQueueRemovePlaylist(st, names, paths, dryRun, stdout, stderr)` 现在是 `--queue-remove` 与 `--queue-remove-playlist` 的合并入口：加载全部曲库曲目得到 path→ID 映射，收集要删除的 ID 集合，调用 `removeQueueIDs`。解析参数在 `cli_args.go` 接近文件末尾（约 1540 行）按 `flagProvided` 分派到 `cliArgs` 字段；`--dry-run` 白名单与 `modeCount` 列表决定组合合法性。

## Decisions

1. **旗标形态**：`--queue-remove-search <query>` 为可重复 `stringListFlag`，每次提供都必须非空白（错误 `music-tui: --queue-remove-search requires a non-empty query` → 退出 2）。空白单独一个也不允许。
2. **匹配语义**：复用 `matchLibraryTracks(st, query)` 返回的曲目 ID 集合（与 `--search-queue` 完全一致）；多条查询取并集。队列里不存在于曲库的失效 ID 不因查询而被移除（没有曲目可匹配）。
3. **组合**：`--queue-remove`、`--queue-remove-playlist`、`--queue-remove-search` 任意组合都只算一个模式（`modeCount` 中用 `queueRemoveSet && ...` 的互斥组合改为统一 `queueRemoveAnySet` 计数一次），冲突提示 `--queue-remove* cannot be combined with other modes`。`--dry-run` 白名单加入 `queueRemoveSearchSet`。
4. **输出**：沿用 `removeQueueIDs` 输出的 `Removed <N> tracks from the queue` 与 `Would remove <N> tracks from the queue`。
5. **帮助**：在 `--queue-remove-playlist` 行后新增 `    --queue-remove-search <query>  remove queued tracks matching a search query (repeatable)`；README 对应行同步。`TestHelpIsGroupedAndComplete` 手动列表补上。
