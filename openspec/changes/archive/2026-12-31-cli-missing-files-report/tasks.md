# Tasks
- [x] 1.1 `cmd/music-tui/main.go`：新增 `--missing-files` / `--missing-files-json` 旗标、`cliArgs` 字段、parse 互斥、帮助（Library 组）、`collectMissingFiles` 与两个运行函数。
- [x] 1.2 `cmd/music-tui/main_test.go`：解析与互斥测试；存在/缺失混合曲库的文本与 JSON 输出测试；空库与全部存在测试。
- [x] 1.3 `README.md`：Library 表新增行。
- [x] 2. 门禁：`gofmt -l cmd internal`、`go generate ./...`、`go build ./...`、`go vet ./...`、`go test ./...`、`go test -race $(go list ./... | grep -v internal/audio)`、`golangci-lint run ./...`；CHANGELOG；归档；`openspec validate --all --strict`。
