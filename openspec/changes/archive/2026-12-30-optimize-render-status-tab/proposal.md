## Why

每帧渲染里标签栏 `renderTabBar` 与状态栏 `renderStatusBar` 仍通过多个 `lipgloss.Style.Render` 拼接：`Style.Render` 会做逐行 `getLines`/`cellbuf.Wrap`、`strings.Split` 等处理，但这两处输入都是已知单行短文本，宽度与纯样式序列可以直接拼装。profile 中两者合计约占 `BenchmarkViewNormal10K` 的 10–15%。

## What Changes

- 新增 `styleANSI(style, s)` 风格辅助函数（仅用于单行、无换行/制表符的输入）：按 lipgloss 的 `Foreground`/`Background`/`Bold` 组合顺序写出 `ESC[...m` + s + `ESC[0m`，颜色解析复用 `parseHexStop`；对无样式输入原样返回。保持与 lipgloss `Render` 逐字节一致（含 Ascii/无颜色档位不加转义）。
- 标签栏与状态栏改用该辅助函数直接拼装，不再经过 `Style.Render` / `getLines` / `Wrap`。

## Capabilities

无行为变化，纯实现优化；不新增或修改行为规格。

## Impact

- 代码：`internal/tui/render.go`、`internal/tui/render_tab_tracklist.go`、`internal/tui/render_statusbar.go`
- 不受影响：所有渲染输出（golden 快照逐字节一致）
