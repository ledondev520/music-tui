## Why

Mini Player 与全屏播放器每帧仍用 `styleCentered.Width(w).Render(...)`、`stylePlayerArtist.Width(w).Align(Center).Render(...)`、`styleTime.Width(w).Align(Center).Render(...)`、`styleLyricNormal.Align(Center).Width(w).Render(...)` 等 lipgloss 样式渲染单行文本。`Style.Render` 每次都要解析样式属性、`cellbuf.Wrap`（即使文本宽度不足也逐 grapheme 迭代）、`getLines` 重新测量、`alignTextHorizontal` 拼接。profile 中 `buildMiniPlayerContent` 的 `Style.Render` 仍占整体约 20%。

## What Changes

- 新增 `centerPad(s string, w int) string` 与 `centerPadStyled(s string, w int, fg string) string`：按 lipgloss `Align(Center)`+`Width(w)` 的语义（奇数余量放右侧），对已 ≤ w 的单行文本直接补齐；超宽文本回退 lipgloss 原样式（保持逐字节一致，包括超宽折行）。
- Mini Player/全屏播放器中的封面行、进度条行、时间行、艺人/专辑行、歌词预览行、控制栏行及标题栏替代部分改用该辅助函数。

## Capabilities

无行为变化，纯实现优化；不新增或修改行为规格。

## Impact

- 代码：`internal/tui/render.go`、`internal/tui/render_player_mini.go`、`internal/tui/render_player_full.go`、`internal/tui/render_lyrics_mini.go`
- 不受影响：所有渲染输出（golden 快照逐字节一致）
