# Design

`cmd/playtest` 无任何引用（全仓 grep）。删除后 `go build ./...`、`go vet ./...` 与测试不受影响。
