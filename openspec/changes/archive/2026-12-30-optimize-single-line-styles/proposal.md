## Why

各视图表头、分隔线、提示 chip、输入提示符与浮层标题/正文仍在每次渲染时调用 `stylePanelTitle.Render`、`styleTrackMeta.Render`、`styleDivider.Render`、`styleSearchPrompt.Render`、`styleOverlayTitle.Render`、`styleOverlayKey.Render`、`styleOverlayValue.Render`、`styleOverlayMuted.Render` 等。它们都是单行纯前景/粗体样式，与 `ansiStyled` 已完全等价；`Style.Render` 的样式解析、`strings.Split` 与 `cellbuf.Wrap` 属于纯开销。`BenchmarkViewFullscreen10K`、`BenchmarkViewNormal10K`、`BenchmarkRenderGroupList10K` 与 `BenchmarkRenderAddTracksPanel` 均受益。

## What Changes

- 将这些单行样式调用替换为 `ansiStyled(s, fg, "", bold)`（等价的前景/粗体组合），并删除不再使用的样式变量；保留需由 lipgloss 处理宽度/对齐或背景填充的样式（如 `styleOverlayBox`、设置选中行等）。

## Capabilities

无行为变化，纯实现优化；不新增或修改行为规格。

## Impact

- 代码：`internal/tui/render.go`、`render_tab_*.go`、`render_tracklist_shared.go`、`render_overlays.go`、`render_player_full.go`、`context_*.go`、`layout.go`
- 不受影响：所有渲染输出（golden 快照逐字节一致）
