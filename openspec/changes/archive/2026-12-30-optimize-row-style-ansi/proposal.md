## Why

曲目列表每可见行仍调用 `style.Render(line)`（`styleTrackRowDefault` / `styleTrackRowSelected` / `styleTrackRowPlaying` / `styleTrackRowPlayingSelected`），在 `BenchmarkViewNormal10K` 的 profile 中占 `renderSharedTrackList` 的主要部分（约 15%）。这些样式只是单行前景/背景/粗体组合，且行内容不含换行/制表符。此外 cover placeholder、`styleModeIcon`、`stylePanelTitle`、`styleTrackMeta` 等单行片段仍走 lipgloss `Style.Render`。

## What Changes

- 曲目行按状态用 `ansiStyled` 直接包裹，保持与 lipgloss 输出逐字节一致（TrueColor 下填充空格带背景/粗体，前景仅作用于内容需注意 lipgloss 的 whitespace 规则——测试对齐）。
- `styleModeIcon` 等单行片段若与 `ansiStyled` 等价则替换；风险过高的回退保留 lipgloss。

## Capabilities

无行为变化，纯实现优化；不新增或修改行为规格。

## Impact

- 代码：`internal/tui/render_tracklist_shared.go` 等
- 不受影响：所有渲染输出（golden 快照逐字节一致）
