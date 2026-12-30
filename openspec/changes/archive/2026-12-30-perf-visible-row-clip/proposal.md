# Proposal: perf-visible-row-clip

## Why

`BenchmarkViewNormal10K` 当前约 107µs/帧；CPU profile 显示 48% 时间花在 `strWidth`（含 `narrowSingleWidthRune`），其中 `measurePanelLinesInto` 占 8.5%、`writeRowMid` 占 6%。这些路径每一帧都对完整可见行文本逐字符重新测量宽度，而同一行宽度在过滤/数据不变时是稳定的，且多处在已经测量过宽度后再次调用 `strWidth`。属于纯实现优化，行为不变。

## What Changes

- `measurePanelLinesInto`（`renderPanelBorder` 的前置校验）：ASCII 快路径已经逐行累加宽度；非 ASCII 连续段逐次调用 `strWidth(content[start:i])` 时每次重新识别 UTF-8 序列并在 `narrowSingleWidthRune` 的巨型 switch 上逐 rune 判定。改为在 `strWidth` 内对「BMP 常见窄字符」先做范围快速判定并对连续 ASCII 段走 IndexByte 块扫描（保持 `ansi.StringWidth` 回退完全不变），同时在 `measurePanelLinesInto` 中复用同一行内已扫描过的宽度；并缓存 `narrowSingleWidthRune` 对 3 字节 CJK/常见符号的结果（小型固定查找表或按 rune 范围早退：CJK 统一表意文字 0x4E00–0x9FFF、假名、韩文音节、全角均为双宽 → 直接回退 `ansi.StringWidth`，不必走 switch）。
- `writeRowMid`/`clipRowMeasured` 等已经知道行宽的位置改为传入已知宽度，避免再次 `strWidth`（逐个调用点核对）。
- 新增基准对比与等价性测试（现有 golden 全量覆盖输出）。

## Impact

- `internal/tui/render.go`、`render_tracklist_shared.go`、`render_overlay*` 中重复测量点。
