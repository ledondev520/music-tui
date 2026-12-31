# Tasks
- [x] 1.1 `internal/store/playlist.go`：抽出只读 `UniqueCopyName` / `UniquePlaylistName`，`DuplicatePlaylistNamed` / `CreateUniquePlaylist` / `CreatePlaylistFromTrackIDs` 复用；补测试。
- [x] 1.2 `cmd/music-tui/main.go`：为 12 个 run* 函数加 `dryRun` 参数与预览摘要；dispatch 透传 `cli.dryRun`；`parseArgsFull` 扩展 `--dry-run` 允许模式与帮助文本。
- [x] 1.3 `cmd/music-tui/main_test.go`：更新既有调用签名；新增解析与预览测试（断言数据不变 + 摘要文案 + 校验错误仍非 0）。
- [x] 1.4 `README.md`：更新 `--dry-run` 说明与相关表格列。
- [x] 2. 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`、`golangci-lint run ./...`；CHANGELOG；归档；`openspec validate --all --strict`。
