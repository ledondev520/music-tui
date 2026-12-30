# Design

- `renderScrollableOverlayLazy` 的可见行窗口一次组装：`clipRowMeasured` 对单行且宽度≤innerW 的行返回 `{text, width}`，超宽/含控制字符行走懒构建的 `MaxWidth` 样式并标记 width=-1，由 `renderOverlayBoxRows` 在裁剪后测量。水平滚动条附加到末行（hint）时该行重置为未测量，保证宽度仍由 box 渲染器统一计算。
- 行切片使用 `[64]overlayBoxRow` 栈缓冲，仅在超过 64 行时堆分配；嵌套的 `all` 字符串切片分配随之消失。
- `renderOverlayBoxRows` 保留原有回退条件（innerW<1、空行、含 `\n\t\r`、最宽行>innerW），回退时从 `overlayBoxRow` 还原字符串切片调用 `styleOverlayBox.Render(joinVerticalLeft(...))`，与旧路径逐字节一致。
- `settingsRowLine` 的 Ascii 快路径只在 `profile == "Ascii"`、lineW≥1、无 `\n\t\r` 且 strWidth≤lineW 时生效：宽度等于 lineW 直接返回原串，否则单 builder 写入原串与补齐空格；其他情况仍走 lipgloss。

## 验证

- `go test ./internal/tui/ -run 'TestSettings|TestGolden|TestOverlay'` 全部通过（逐字节一致，含 4 种 profile golden）。
- 新增 `TestRenderOverlayBoxRowsMatchesSized`、`TestRenderOverlayBoxRowsUsesPrecomputedWidths`、`TestClipRowMeasuredReportsWidth`。
- `BenchmarkRenderSettingsOverlay`（Ascii）：ns/op 约 33–36 µs → 22–24 µs，allocs/op 45 → 31，B/op 约 22.9 KB → 21.5 KB。
