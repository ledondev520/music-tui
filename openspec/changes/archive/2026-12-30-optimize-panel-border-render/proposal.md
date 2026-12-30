## Why

各面板（曲目列表、分组列表、歌单、Mini Player、全屏播放器、迷你歌词）每帧都调用 `stylePanelBorder.Width(innerW).Height(innerH).Render(content)`。`lipgloss.Style.Render` 会对整块内容执行 `cellbuf.Wrap`（逐 grapheme 重排）、逐行 `getLines`（`ansi.StringWidth`）与对齐补齐，然后再套边框——即使内容每行都已经落在面板宽度内。CPU profile 中 `renderSharedTrackList` 的边框渲染与 `renderMiniPlayer` 的边框渲染合计约占 `BenchmarkViewNormal10K` 一半耗时，其中 `cellbuf.Wrap` 单项约 15%。

## What Changes

- 新增 `renderPanelBorder(content, innerW, innerH)`：当内容不含制表符/回车/其他控制字符且每行显示宽度 `<= innerW` 时，直接按 `lipgloss` 边框语义拼装（用同一个 `stylePanelBorder` 前景色渲染 `╭─╮│╰╯`，逐行补齐到 `innerW`，行数不足 `innerH` 时补空行），跳过 `Wrap` 与逐行重测；其余情况回退到 `stylePanelBorder.Width(innerW).Height(innerH).Render(content)`，输出逐字节一致。
- 所有 `stylePanelBorder.Width(...).Height(...).Render(...)` 调用点改用该辅助函数。

## Capabilities

无行为变化，纯实现优化；不新增或修改行为规格。

## Impact

- 代码：`internal/tui/render.go` 及所有面板渲染调用点
- 不受影响：所有渲染输出（golden 快照逐字节一致）
