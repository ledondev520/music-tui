# Tasks

## 1. 搜索历史存储

- [x] 新增 `internal/store/search_history.go`（`SearchHistoryLimit`、`DecodeSearchHistory`、`EncodeSearchHistory`）与 `KeySearchHistory`。
- [x] 更新 `internal/tui/keys_search.go`、`internal/tui/new_app.go` 持久化与恢复。
- [x] 测试：`go test ./internal/store ./internal/tui -run 'SearchHistory' -count=1`。

## 2. 分组视图导出 M3U

- [x] `internal/tui/keymap.go` 新增 `actionGroupExportM3U`（w）与 `actionGroupExportAllM3U`（W），仅在 `scopeGroup` 绑定；`internal/tui/i18n.go` 增补中英文文案。
- [x] `internal/tui/groups.go` 处理两个动作，`internal/tui/actions_playlist.go` 新增批量导出命令与消息，`internal/tui/update.go` 处理 `groupBatchExportedMsg`。
- [x] 测试：`go test ./internal/tui -run 'Group.*Export|Golden' -count=1`。

## 3. CLI `--clear-search-history`

- [x] `cmd/music-tui/cli_data.go` 新增 `runClearSearchHistory`，`cli_args.go` 注册旗标、校验、`--dry-run` 允许与互斥，`main.go` 分发；更新帮助测试旗标列表。
- [x] 测试：`go test ./cmd/music-tui -run 'ClearSearchHistory|HelpIsGroupedAndComplete' -count=1`。

## 4. 规格与文档

- [x] 更新 specs、`README.md`、`CHANGELOG.md`，`go generate ./...` 刷新键位表。
- [x] 门禁：`gofmt -l cmd internal`、`go build ./...`、`go vet ./...`、`go test ./... -count=1`、`go test -race $(go list ./... | grep -v internal/audio) -count=1`、`golangci-lint run ./...`、`openspec validate --all --strict`。
