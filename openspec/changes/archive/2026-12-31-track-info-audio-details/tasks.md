# Tasks

## 1. 扫描与存储

- [x] 1.1 `internal/library/track.go` / `scanner.go`：新增 `SampleRate`、`Channels`、`BitsPerSample` 并在解码时填充。
- [x] 1.2 `internal/store`：迁移 8 加三列；全部曲目查询与 upsert 读写新列。

## 2. 展示与文档

- [x] 2.1 `internal/tui`：`formatAudioInfo`、信息浮层 `Audio` 行、i18n、README 功能表。

## 3. 测试与验证

- [x] 3.1 库、存储、TUI 新增用例；golden 如需更新。
- [x] 3.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
