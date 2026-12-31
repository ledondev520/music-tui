# Tasks

## 1. 库层

- [x] 1.1 `internal/library/display.go`：`FormatFileSize`、`FormatAudioInfo`（从 TUI 迁移，保持字节一致）与单测；TUI 调用处改为委托。

## 2. CLI 层

- [x] 2.1 `cmd/music-tui/main.go`：`--track-info` / `--track-info-json` 旗标、校验、模式计数、冲突分支、`runTrackInfo` / `runTrackInfoJSON`、帮助文本（Library 组）、`cliArgs` 字段与分发。
- [x] 2.2 `README.md`：功能行补充说明。

## 3. 验证

- [x] 3.1 `cmd/music-tui/main_test.go`：解析、帮助、互斥、文本字段、JSON 字段与 `null` 时间、未知路径退出 1。
- [x] 3.2 全套门禁（含 golden）；CHANGELOG；归档；`openspec validate --all --strict`。
