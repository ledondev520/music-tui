# Tasks

## 1. 缓存计数

- [x] 1.1 `internal/lyrics/cache.go`：新增 `CachedProvider.CountCache() (int, error)`（统计 `*.json` 条目数，不含 `.cache-*.tmp`，目录不存在返回 0），与 `ClearCache` 共用辅助；`cache_test.go` 补充测试。

## 2. CLI 层

- [x] 2.1 `cmd/music-tui/main.go`：`--dry-run` 旗标、`cliArgs` 字段、校验（必须搭配六种清理模式之一）、帮助文本（General 组或 Settings & data 组—选 General 组）、分发到现有 `runClear*` / `runUnsetSettings` 的 dry-run 分支或新增参数；试运行文案 `Would clear ...` / `Would remove ...`。
- [x] 2.2 `README.md`：功能行补充 `--dry-run`。

## 3. 验证

- [x] 3.1 `cmd/music-tui/main_test.go`：解析与互斥；六种清理模式在 `--dry-run` 下打印 `Would ...` 且数据未变，随后真实执行仍打印 `Cleared ...` / `Removed ...`；`TestHelpIsGroupedAndComplete` 补充。
- [x] 3.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
