# Tasks

## 1. CLI 层

- [x] 1.1 `cmd/music-tui/main.go`：扩展 `--dry-run` 允许集合与错误提示；为 `runDeletePlaylist`、`runQueueRemove`、`runQueuePrune`、`runPlaylistAdd`、`runPlaylistRemove` 增加 dry-run 分支与 `Would ...` 文案。
- [x] 1.2 `README.md`：功能行补充新增可试运行模式。

## 2. 验证

- [x] 2.1 `cmd/music-tui/main_test.go`：`TestRunDryRunPlaylistAndQueue` 覆盖五种模式（预览文案、数据未变、随后真实执行成功）；解析测试补充非法组合。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
