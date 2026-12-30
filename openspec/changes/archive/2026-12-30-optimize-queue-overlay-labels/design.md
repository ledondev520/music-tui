# Design

- 保持第一遍扫描计算 `timeColW`（宽度只依赖数字个数：`mm:ss` 5 列，`h:mm:ss` 7 列? `formatDuration` 只输出 `mm:ss`/更长分钟，宽度 `max(5, 2+digitsWidth(sec/60)) + 3`；直接调用 `writeDuration` 进栈上 `[16]byte` 再求 `strWidth` 避免分配）。
- `rowAt` 内若 `timeColW > 0` 且该行时长有效且放得下，用 `var tbuf [16]byte; n := writeDuration(tbuf[:], 0, dur)` 写入时间列而非使用预生成 `timeLabels[i]`；行填充空格按 `timeColW - n` 计算（`mm:ss` 均为 ASCII 等宽 1 列，`n` 即显示宽度）。
- 移除 `timeLabels []string` 分配。

## 验证

- 全部 golden、`TestQueueOverlay*` 通过；`BenchmarkRenderQueueOverlay200` allocs 显著下降。
