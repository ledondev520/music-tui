# Design

- `strWidth(s)` 的 ASCII 分支改为批量扫描连续可打印 ASCII 字节（`b >= 0x20 && b < 0x7f`）后再一次性累加长度，减少逐字节 switch 分派；非 ASCII 3 字节路径里，若解码 rune 落在已知宽字符区间（CJK 等）直接 `ansi.StringWidth` 回退（与原来 `narrowSingleWidthRune == false` 的返回值一致），仅对可能窄的区段调用 `narrowSingleWidthRune`；`narrowSingleWidthRune` 增加热点范围预判（例如 `r >= 0x4E00 && r <= 0x9FFF` 直接 false，避免进入长 case 列表）。
- 在 `measurePanelLinesInto` 的非 ASCII 段循环中，逐 rune 累加宽度而不是每个连续段调用一次 `strWidth`（复用同一解码循环，避免函数调用与重复 UTF-8 解析）。
- 核对 `writeRowMid` 是否有对完整行文本调用 `strWidth` 的地方：若行文本宽度已在 `clipRowMeasured` 计算过，直接传递宽度参数。
- 以 `BenchmarkViewNormal10K`、`BenchmarkViewFullscreen10K`、`BenchmarkRenderQueueOverlay200` 前后对比；所有 golden 测试须保持不变。

## Verification

- 全量 `go test ./...`（含 golden 与 profile golden）。
- 基准对比输出记入 CHANGELOG。
- 全套门禁。
