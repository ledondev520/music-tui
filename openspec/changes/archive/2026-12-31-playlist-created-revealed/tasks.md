# Tasks
- [x] 1.1 `internal/tui/actions_playlist.go`：`cmdCreatePlaylist` / `cmdCreatePlaylistAndAdd` / `cmdCreatePlaylistAndAddMany` 成功后设置 `focusPlaylistID`。
- [x] 1.2 `internal/tui` 测试：列表层新建聚焦、过滤生效时聚焦、内联新建聚焦、store 错误不改变光标。
- [x] 1.3 `README.md` 歌单功能行补充新建后聚焦说明。
- [x] 2. 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`、`golangci-lint run ./...`；CHANGELOG；归档；`openspec validate --all --strict`。
