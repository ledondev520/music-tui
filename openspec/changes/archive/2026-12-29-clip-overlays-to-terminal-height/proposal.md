## Why

极窄终端（宽度已由上一轮 `clipToTerminal` 处理）下，终端高度不足时浮层（帮助、信息、设置、队列、添加歌单、删除确认）的固定内容（标题行、分割线、footer、边框与上下边距）仍会超出终端高度：`renderScrollableOverlay` 在 `maxInner` 不足时只保证正文至少 1 行，最终渲染行数可超过 `a.H`（例如 H=6 时队列浮层渲染 9 行），导致浮层底部与内容被终端滚出或截断错位。成熟 TUI 会把弹层裁剪在其可视区域内。

## What Changes

- 对浮层（`renderScrollableOverlay` 的最终输出）增加按终端高度的裁剪：当渲染结果行数超过 `max(a.H, 1)` 时，保留完整行并裁掉超出部分，确保任何浮层渲染的行数不超过终端高度；正常高度下输出不变。
- 更新 app-shell 规格：「浮层在窄终端不溢出」补充高度方向约束。
- 新增测试：对多个浮层在 H=1..12 的极矮终端渲染，断言无 panic 且行数不超过终端高度（必要时含末尾 newline 约定），正常高度下不受影响。

## Capabilities

`app-shell`：扩展「浮层在窄终端不溢出」要求覆盖高度方向。

## Impact

- 代码：`internal/tui/render.go`（或 `render_overlays.go` 的 `renderScrollableOverlay`）、`internal/tui/width_test.go`
- 不影响正常终端高度下的浮层布局与滚动行为。
