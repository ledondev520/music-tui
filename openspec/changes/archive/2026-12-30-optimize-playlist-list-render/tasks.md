## 1. 实现

- [x] 1.1 `internal/tui/render_tab_playlist.go`: `renderPlaylistListLevel` TrueColor/Ascii 行直接写入 `sb`，其余配置沿用临时 builder。
- [x] 1.2 `internal/tui/render.go`: `writeFitWidthLeftRow` 截断分支增加可打印 ASCII 快速路径，避免中间字符串分配。

## 2. 验证

- [x] 2.1 运行全部 golden、宽度与行格式测试；对比 `BenchmarkRenderPlaylistListLevel` 前后 ns/op 与 allocs/op。
- [x] 2.2 全套门禁（gofmt、generate、build、vet、test、race、golangci-lint）；CHANGELOG；归档。
