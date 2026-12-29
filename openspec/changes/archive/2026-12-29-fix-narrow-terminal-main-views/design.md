## Context

`render()` 组合标签栏、主面板（曲库/分组/歌单/迷你播放器/全屏）与状态栏。各面板在正常宽度（≥14 列）下已能自适应，但当终端宽度低于 14 列时：
- `trackListOuterW` 在 `showMiniPlayer()` 为 false 时返回 `a.W`，`trackListInnerW()` 为 `W-2`，W=1 时为 -1，分隔线 `strings.Repeat("─", innerW)` panic。
- 全屏 `fullPlayerInnerW()` 已夹紧到 1，但 `avail := w - 2` 为 -1，`centeredGradientText` 中 `pad` 为负导致 panic。
- 标签栏、状态栏、面板边框本身有最小宽度，可能超过终端。

## Decisions

- 保留现有各面板布局逻辑，只做边界夹紧（clamp），正常宽度下行为与输出不变。
- 在 `render()` 最外层加 `clipToTerminal`：逐行检查，若超过 `a.W` 用 `ansi.Truncate` 截断；所有行都未超宽时直接返回原字符串（零分配）。
- 不新增最小终端宽度限制，窄终端仍可用、可退出。
