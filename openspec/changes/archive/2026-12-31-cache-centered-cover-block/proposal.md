## Why

`BenchmarkViewNormal10K` 约 40µs/op、15 allocs/op，其中 `writeCenteredBlock` 处理封面占位块占约 5% CPU：每帧都重新用 `strWidth` 测量封面每一行、扫描换行并重写左右填充。封面渲染结果已在 `App.coverRendered` 缓存，但「居中嵌入 w 列」这一步未缓存，导致同一封面在相同宽度下反复重算。

## What Changes

- 在 `App` 上缓存封面居中块（按 `coverRendered` 指针/宽度/目标宽度/profile 失效）：`writeCenteredBlock` 的通用快路径不变，新增 `writeCenteredCachedBlock` 供小播放器与全屏播放器直接写入已缓存的居中行，避免每帧重复 `strWidth` 与左右填充计算。
- 输出逐字节不变（与旧路径逐字节对比测试矩阵：Ascii/TrueColor/ANSI256、不同宽度、含宽字符与空封面）。
- `BenchmarkViewNormal10K` 与 `BenchmarkViewFullscreen10K` 应有可见下降。

## Capabilities

纯性能优化，无行为变化：不新增或修改行为规格（`skip_specs: true` 的文档说明：仅在 `app-shell` 规格补充渲染输出逐字节不变的要求）。

## Impact

- `internal/tui/app.go`、`internal/tui/render.go`、`internal/tui/render_player_mini.go`、`internal/tui/render_player_full.go`、新增等价测试与基准对比。
