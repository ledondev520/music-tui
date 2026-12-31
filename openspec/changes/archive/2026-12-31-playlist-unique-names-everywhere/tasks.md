# Tasks
- [x] 1.1 `internal/store/playlist.go`：`CreatePlaylist` 拒绝空白名称；`CreatePlaylistFromTrackIDs` / `ImportPlaylist` 对保留名使用唯一后缀。
- [x] 1.2 `internal/tui/actions_playlist.go`：三个创建命令改用 `CreateUniquePlaylist`，成功提示改用实际名称。
- [x] 1.3 测试：store（保留名后缀、空白拒绝）、TUI（重名后缀与提示、保留名拒绝）、CLI 受影响命令。
- [x] 1.4 `README.md` 说明。
- [x] 2. 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`、`golangci-lint run ./...`；CHANGELOG；归档；`openspec validate --all --strict`。
