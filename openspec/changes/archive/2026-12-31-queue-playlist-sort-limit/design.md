# Design
- 校验：`--sort-by` 与 `--limit` 的允许集合追加 `searchQueueSet`、`queuePlaylistSet`、`queuePlaylistNextSet`、`createPlaylistSet`；错误文案补充相应选项名。
- `runSearchTracks`：在 `matched` 获取后，无论 `queue` 与否都先 `sortTracksByField(matched, sortBy)` 与 `applyLimit(matched, limit)`，再分别走打印或入队分支。
- `runQueueFromPlaylist(st, name, front, query, sortBy string, limit int, dryRun, ...)`：`filterTracksByQuery` 后 `sortTracksByField` 与 `applyLimit`。
- `runCreatePlaylist(st, name, paths, query, sortBy string, limit int, dryRun, ...)`：`--query` 匹配结果先 `sortTracksByField` 与 `applyLimit`；`--track` 路径分支不变。
- `main.go` 分派传入 `cli.sortBy, cli.historyLimit`。
- 现有测试 `TestParseArgsListLimit` 的拒绝用例 `--search-queue x --limit 2` 与 `TestParseArgsSortReadLists` 的 `--search-queue x --sort-by title` 改为接受列表，并新增非法字段 / 0 限制拒绝用例。
