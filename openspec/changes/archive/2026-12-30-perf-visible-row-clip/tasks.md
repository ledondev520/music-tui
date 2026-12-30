## 1. 实现

- [x] 1.1 `internal/tui/render.go`: `strWidth` ASCII 批量扫描、3 字节宽字符早退、`narrowSingleWidthRune` 热点预判。
- [x] 1.2 `internal/tui/render.go`: `measurePanelLinesInto` 内联非 ASCII 段宽度累加。
- [x] 1.3 检查 `writeRowMid`/`clipRowMeasured` 重复测量并传参复用。

## 2. 测试与验证

- [x] 2.1 基准前后对比；全套门禁；CHANGELOG；归档。
