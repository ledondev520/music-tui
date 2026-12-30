## 1. 存储层

- [x] 1.1 追加 migration v5 的 `play_history` 表与索引，`PruneMissing` 清理孤儿历史。
- [x] 1.2 新增 `internal/store/history.go`：`RecordPlay`、`RecentTracks`、`HistoryCount`，并补单元测试（去重、最新在前、上限裁剪、孤儿跳过、空库）。
- [x] 验证：`go test ./internal/store/...`

## 2. TUI 状态与键位

- [x] 2.1 新增 `overlayRecent`、`RecentState`、`scopeOverlayRecent`；`activeScopes`、`dispatchAction`、`closeOverlay`、`globalAction` 接入。
- [x] 2.2 注册 `replay.open`/`replay.close`/`replay.play_selected`；导航动作 scopes 加入 `scopeOverlayRecent`；补 `i18n.go` 中英文案、`icons.go` 历史图标。
- [x] 2.3 `playResultMsg` 成功后经 `tea.Cmd` 记录历史；打开浮层时加载历史；`handleRecentAction` 实现导航/播放选中/关闭。
- [x] 验证：`go test ./internal/tui/...`

## 3. 渲染与文档

- [x] 3.1 `renderRecentOverlay` 与 `render.go` 浮层分派；空态、选中行、播放中标记、Ascii 纯文本。
- [x] 3.2 `go generate ./...` 回填 README 键位表；新增 TUI 测试与 golden `recent.golden`（空历史与有历史）。
- [x] 验证：`gofmt -l cmd internal`、`go generate ./...`、`go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`、`golangci-lint run ./...`

## 4. 归档

- [x] 4.1 更新 CHANGELOG `[Unreleased] ### Added`，`openspec validate --all --strict`（13 项），归档并 squash 提交。
