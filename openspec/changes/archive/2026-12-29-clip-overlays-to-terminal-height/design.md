## Context

`renderScrollableOverlay` 使用 `topPad`（0）与 `lipgloss.Place(a.W, a.H-topPad, ...)` 垂直居中；当浮层自身最小高度（边框 2 + 上下 padding 2 + 标题 2 + 正文 1 + hint 2 = 9 行）大于 `a.H` 时，`lipgloss.Place` 仍返回完整浮层，导致输出行数超过终端高度。宽度方向已有 `clipToTerminal` 兜底，渲染入口 `render()` 对主视图与浮层统一调用。

## Decisions

- 在 `render()` 的 `clipToTerminal` 之外新增按 `a.H` 截断行的兜底（仅当行数超过 `a.H` 时生效），或在 `renderScrollableOverlay` 末尾裁剪最终字符串。选择在 `render()` 统一处理：对浮层与主视图一致，正常高度（行数 ≤ a.H）不改变任何输出，也不影响 golden。
- 保留现有 `maxInner` 最小正文逻辑，避免正文被裁成 0 行；裁剪仅作为终端高度硬上限。
