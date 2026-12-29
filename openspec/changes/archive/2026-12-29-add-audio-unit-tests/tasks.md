## 1. 音频纯逻辑测试

- [x] 1.1 在 `internal/audio/player_test.go` 补充 `retroProcessor`、`retroParams`、`volumeDB`、`retroTargetRate` 单测
- [x] 1.2 新建 `internal/audio/source_test.go` 覆盖 `LocalSource.Open` 错误分支

## 2. 验证

- [x] 2.1 运行 `gofmt`、`go vet ./...`、`go test ./...` 与 race 门禁
