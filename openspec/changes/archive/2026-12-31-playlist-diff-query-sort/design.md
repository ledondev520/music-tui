# Design
- 校验：`--query` 允许条件追加 `playlistDiffSet || playlistDiffJSONSet`；`--sort-by` 允许条件追加 `!playlistDiffSet && !playlistDiffJSONSet` 反向排除并补充错误文案；`--limit` 同理。
- 函数签名：`computePlaylistDiff(st, srcName, targetName, common, onlyInTarget, query, sortBy string, limit int, stderr)` 在计算 `res.tracks` 之后依次 `filterTracksByQuery`、`sortTracksByField`、`applyLimit`，再返回；`runPlaylistDiff(st, src, target, common, onlyInTarget, query, sortBy string, limit int, stdout, stderr)` 与 `runPlaylistDiffJSON(...同参...)` 透传。
- `main.go` 分派传入 `cli.exportQuery, cli.sortBy, cli.historyLimit`。
- 测试更新已有 call sites（追加 `"","",0`），新增 `TestParseArgsPlaylistDiffFilters` 与 `TestRunPlaylistDiffFilters`。

## 验收
- `go test ./cmd/music-tui -run 'TestParseArgsPlaylistDiff|TestRunPlaylistDiff'`。
