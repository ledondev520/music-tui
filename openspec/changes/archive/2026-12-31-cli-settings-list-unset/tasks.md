# Tasks

## 1. Store 层

- [x] 1.1 `internal/store/db.go`：`AllSettings`、`DeleteSettings`；`settings_batch_test.go` 覆盖排序/空库/删除计数/重复键/空键。

## 2. CLI 层

- [x] 2.1 `cmd/music-tui/main.go`：`--list-settings`、`--list-settings-json`、`--unset-setting`（可重复）、校验、模式计数、冲突分支、`runListSettings` / `runListSettingsJSON` / `runUnsetSettings`、帮助文本（Settings & data 组）、`cliArgs` 字段与分发。
- [x] 2.2 `README.md`：歌单与收藏功能行补充说明。

## 3. 验证

- [x] 3.1 `cmd/music-tui/main_test.go`：解析、帮助、互斥、文本与 JSON 输出、空设置 `{}`、unset 计数与缺失键、错误参数。
- [x] 3.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
