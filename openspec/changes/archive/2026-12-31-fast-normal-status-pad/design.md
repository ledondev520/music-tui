# Design: 主界面框架直出避免整帧重扫宽度

## 快速路径条件

在 `renderUnclippedWidthSafe` 的普通分支中，先算 `tab`、`body`、`status`：

1. `topPad == 0`
2. `blockLinesWidth(tab, a.W)` 且 `blockLinesWidth(body, a.W)`
3. `sw := strWidth(status)` 不超过 `a.W`

三条同时成立时，按 `tab\nbody\nstatus + (a.W-sw) 个空格` 直接写入预分配 builder 并返回 `frameWidthSafe=true`。状态栏是单行，`strWidth` 一次即可；这与 `joinVerticalLeft` 的补齐语义一致（补齐到最宽块 = a.W）。

## 为何不改变其他路径

当状态栏本身超过 `a.W`（极窄终端）或任一块行宽不等于 `a.W`（如右侧面板未展开、折叠布局等）时，仍走 `joinVerticalLeft` 并让 `clipToTerminal` 完成终端宽度裁切，保持现有极端宽度行为与既有测试不变。

## 验证

- 对比 `BenchmarkViewNormal10K` 前后 ns/op 与 allocs/op。
- 全套 golden（Ascii 与三种色彩 profile）逐字节不变。
