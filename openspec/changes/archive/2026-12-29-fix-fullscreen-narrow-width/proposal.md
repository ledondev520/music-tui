Why: 全屏视图左侧播放器面板宽度有 24 列下限，但全屏歌词面板直接使用 W 减去左侧宽度；当终端宽度小于 24 列时全屏歌词宽度变成非正数，渲染出的面板/文本会错位或产生负宽度内容，极小终端下布局不可用。

What Changes: 终端宽度不足以容纳两个并排面板时，全屏视图按可用宽度只显示右侧内容或将左右面板宽度夹紧到最小有效值，保证任何终端宽度下全屏渲染不出现负宽度、溢出终端宽度。

Capabilities: playback-control（修改）。

Impact: 影响 internal/tui/layout.go 的全屏面板宽度计算、render_player_full.go（如需要）与 playback-control 规格。

Non-Goals: 不改变正常宽度（>= 两个面板最小宽度）下的布局比例。
