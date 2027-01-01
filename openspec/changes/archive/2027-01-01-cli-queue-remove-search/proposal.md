## Why

队列已有 `--queue-remove <path>`（按路径逐条移除）和 `--queue-remove-playlist <name>`（按歌单整单移除），以及 `--search-queue <query>`（按共享搜索语义追加匹配曲目到队列）。但用户无法按查询从队列中批量移除（例如清掉所有 live 版本或某位艺术家的曲目）。成熟播放器/列表工具（如 foobar2000 Run services）通常允许用同一套查询过滤后移除。新增 `--queue-remove-search <query>`：用与 `--search-queue` 及 TUI 相同的共享搜索语义（含字段前缀、引号短语与 `-` 排除词项），移除队列中命中查询的条目，并可与 `--queue-remove <path>` / `--queue-remove-playlist <name>` 组合成同一次移除。

## What Changes

- `cmd/music-tui/cli_args.go`：新增可重复旗标 `--queue-remove-search <query>`（非空校验），加入 `--dry-run` 允许列表、模式计数与冲突提示，合并到现有的组合移除分发。
- `cmd/music-tui/cli_queue.go`：`runQueueRemovePlaylist` 扩展为 `runQueueRemoveMixed(st, names, paths, queries, dryRun, stdout, stderr)`：命中任一查询的曲库曲目 ID（共享搜索语义，仅按曲库曲目匹配，队列中已失效的 ID 不受影响）与路径/歌单对应 ID 合并为 drop 集合并移除一次；摘要仍为 `Removed <N> tracks from the queue` / `Would remove <N> tracks from the queue`。
- `cmd/music-tui/main.go`：分派 `len(cli.queueRemoveSearch) > 0`。
- 测试：`cmd/music-tui/main_queue_remove_search_test.go`，`main_test.go` 帮助旗标列表补 `--queue-remove-search`。
- 文档：README 命令行表格与 `--dry-run`/`--queue-*` 说明，CHANGELOG。

## Impact

- Affected specs: cli-launcher
- Affected code: cmd/music-tui/cli_args.go, cmd/music-tui/cli_queue.go, cmd/music-tui/main.go, cmd/music-tui/main_test.go
