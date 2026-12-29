## Why

全屏与右侧歌词面板用最宽歌词行 `maxTextW` 计算当前播放行的装饰横线宽度（`ruleLen = (w - 2*lyricRuleMargin - 2*lyricRuleGap - maxTextW) / 2`）。当某一行歌词的显示宽度接近或超过面板内部宽度 `w` 时，`ruleLen` 变为负数并按 `< 2` 回退为“仅居中文本”，当前播放行与浏览游标行失去装饰横线，选中定位的视觉反馈消失；同时 `maxTextW` 大于 `w` 时装饰行宽度计算也会溢出。

## What Changes

- 装饰横线计算前把 `maxTextW` 夹紧到面板内部可用宽度（扣除左右边距后），使超长歌词行仍保留居中高亮或游标文本而不破坏装饰行宽度约束。

## Capabilities

- `lyrics-playback`（修改）

## Impact

- 仅影响 `internal/tui/render_lyrics.go` 的装饰行计算与 `lyrics-playback` 规格。

## Non-Goals

- 不改变超长歌词行的截断显示行为。
