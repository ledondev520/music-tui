# Tasks

## 1. 实现

- [x] 1.1 `internal/tui/render.go` 的 `truncate` 改为基于 `ansi.Truncate`
- [x] 1.2 新增 `truncate` 单测（ASCII / CJK / emoji / 短串 / maxW<=1 / 含 ANSI）
- [x] 1.3 记录改动前后 `BenchmarkViewNormal10K` 对比

## 2. 验证

- [x] 2.1 `gofmt -l cmd internal`、`go vet ./...`、`go test ./...`、`go test -race`（排除 audio）
- [x] 2.2 golden 快照无变化（或说明更新）
- [x] 2.3 `openspec validate optimize-truncate-width --strict`
