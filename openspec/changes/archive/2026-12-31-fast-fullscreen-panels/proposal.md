# Proposal: 全屏视图复用面板几何信息

## Why

`BenchmarkViewNormal10K` 已完成面板几何快路径，但全屏视图 `renderFullscreen` 仍走旧路径：左右面板分别经 `renderPanelBorder`（`centerBlock` + 边框）再经 `joinHorizontalTop` 重扫所有行宽，最后 `blockLinesWidth` 再扫一遍整帧，`BenchmarkViewFullscreen10K` 约 55µs/op、`strWidth` 占 29% CPU。

## What Changes

- `renderFullPlayer` 记录左面板 `panelBlock`（`renderCenteredPanelBorder` 生成 `centerBlock` 前后的等价融合路径，不能走直接路径时回退旧逻辑保持逐字节一致）。
- `renderFullLyrics` 记录右面板 `panelBlock`；左右面板以 `joinPanelBlocks` 拼接，免去 `joinHorizontalTop` 的逐行重测。
- `renderFullscreen` 在面板几何已知且宽度恰好为 `a.W` 时跳过 `blockLinesWidth(body, a.W)`，并把 body 行数已知用于高度安全判断。
- 全屏输出逐字节不变，新增等价测试对比快/慢路径。

## Capabilities

纯性能优化，`skip_specs: true`。

## Impact

- `internal/tui/render_player_full.go`、`internal/tui/render.go`、`internal/tui/app.go`、新增等价测试。
