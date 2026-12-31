# Tasks
- [x] 1.1 `cmd/music-tui/main.go`：`--absolute` 旗标与校验、`--query` 扩展配对校验、帮助文本、`runExportPlaylist` 筛选、`absoluteTrackPaths` 并接入各导出路径。
- [x] 1.2 测试：parse 接受/拒绝矩阵、按查询导出筛选（匹配/不匹配/空白）、`--absolute` 导出内容与数据库不变、导出队列/歌单/批量。
- [x] 1.3 `README.md` 更新。
- [x] 2. 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`、`golangci-lint run ./...`；CHANGELOG；归档；`openspec validate --all --strict`。
