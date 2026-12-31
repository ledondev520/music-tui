# Design
- 校验：`--sort-by` 与 `--limit` 允许集合追加 `playlistAddSearchSet || playlistRemoveSearchSet`；错误文案补充对应名称。
- `runPlaylistSearchMutation(st, name, query, sortBy string, limit int, add, dryRun bool, ...)`：`matchLibraryTracks` 后 `sortTracksByField(matched, sortBy)` 与 `applyLimit(matched, limit)` 再走原有追加/移除循环。
- `main.go` 分派传入 `cli.sortBy, cli.historyLimit`；测试 call sites 更新（追加 `"", 0`）。
