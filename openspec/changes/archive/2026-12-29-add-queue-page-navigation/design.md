## Context

`scopeOverlayQueue` 现有绑定：`esc` 关闭、`j/k` 与 `↑/↓` 移动、`g/G` 首尾、`x/delete` 移除、`C` 清空。`actionNavPageDown` 与 `actionNavPageUp` 只绑定在 `scopeTracklist`。队列光标可见性由 `keepQueueCursorVisible()` 通过 `scrollOverlayToCursor` 维护。

## Goals / Non-Goals

- Goals：队列浮层具备与曲目列表一致的翻页键；步长等于可见体高度。
- Non-Goals：不改队列数据模型；不改其他浮层（帮助/信息浮层保持逐行滚动）。

## Decisions

- 在 `keymap.go` 为 `actionNavPageDown` / `actionNavPageUp` 增加 `scopeOverlayQueue`（与 `scopeTracklist` 共用同一动作 ID，键位仍由注册表单一来源）。
- 翻页步长复用浮层可见体高度计算：抽出 `overlayBodyAvail()`（终端高度减去 chrome 行，最低 1），`handleQueueAction` 按该步长移动 `a.cursor` 并调用 `keepQueueCursorVisible()`。
- 备选：直接复用 `trackPageSize()`——它基于主面板高度而非浮层高度，长队列在浮层内翻页会过冲，否决。

## Risks / Trade-offs

- 队列 scope 的键位提示条会在窄终端多出两个 chip；`renderFooterChips` 已有宽度裁剪，低风险。
