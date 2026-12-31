# Tasks
- [x] 1.1 `internal/store/playlist.go`：`RenamePlaylist` 增加空白、保留名、重复名与内置收藏校验；补 `internal/store/playlist_test.go` 用例。
- [x] 1.2 `cmd/music-tui/main.go`：`runRenamePlaylist` 规范化新名称并让 `--dry-run` 执行同样的目标可用性校验；补 `cmd/music-tui/main_test.go`。
- [x] 1.3 TUI：补充重命名冲突的端到端测试（状态栏错误、两个歌单名称不变）。
- [x] 1.4 `README.md` 更新 `--rename-playlist` 说明。
- [x] 2. 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`、`golangci-lint run ./...`；CHANGELOG；归档；`openspec validate --all --strict`。
