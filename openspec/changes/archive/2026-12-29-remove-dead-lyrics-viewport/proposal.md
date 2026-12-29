## Why

`App.lyricsVP`（`bubbles/viewport.Model`）是早期全屏歌词滚动实现遗留的字段：当前全屏歌词由 `renderLyricsScroll` 直接按行渲染，`lyricsVP` 只在 `WindowSizeMsg` 中设置宽高、在 `Update` 中接收 `viewport.Model` 消息（没有任何代码产生该消息），从不参与渲染或输入处理。它占着字段、引入一个不必要的依赖与一次无意义的状态更新。

## What Changes

- 删除 `App.lyricsVP` 字段、`tea.WindowSizeMsg` 中对它的宽高设置、`Update` 中的 `case viewport.Model` 分支，以及 `bubbles/viewport` 导入。
- 无用户可见行为变化。

## Capabilities

无行为契约变化（纯死代码清理），标记 `skip_specs`。

## Impact

- 代码：`internal/tui/app.go`、`internal/tui/update.go`
- 不影响歌词渲染、全屏布局或 `go.mod`（viewport 为 bubbles 模块内包，无单独的 go.mod 条目变化）。
