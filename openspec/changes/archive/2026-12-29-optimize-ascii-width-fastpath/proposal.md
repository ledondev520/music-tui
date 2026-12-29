## Why

10k 曲库渲染 profile 中 51% CPU 花在 `ansi.StringWidth`（内部逐字节走 ANSI 状态机 + grapheme 迭代）。渲染热路径的绝大多数文本（时长、计数、格式、英文标题）是纯可打印 ASCII，每个字节恰好占 1 列，无需进入状态机。

## What Changes

- `strWidth(s)` 增加纯可打印 ASCII 快速路径（字节范围 0x20–0x7e）：直接返回 `len(s)`；遇到任何控制字符、DEL 或非 ASCII 字节则回退到 `ansi.StringWidth`，宽度语义与现实现完全一致。
- 不改动排版、颜色、截断结果或任何行为契约。

## Impact

- 能力：无行为变化；`skip_specs: true`。
- 文件：`internal/tui/render.go`，`internal/tui/truncate_test.go`（或新增宽度单测）。
- 验证：`BenchmarkViewNormal10K` / `BenchmarkRenderQueueOverlay200` 前后对比，golden 全通过。
