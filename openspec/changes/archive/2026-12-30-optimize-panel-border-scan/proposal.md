## Why

`renderPanelBorder` 的快速路径先用 `panelBorderFits` 校验（两遍扫描 content，每行再调用 `strWidth`——含 ANSI 转义的行会退回 `ansi.StringWidth` 逐 grapheme 测量），随后在拼装时又对每行调用一次 `strWidth` 计算右侧补齐空格。profile 中这部分约占 `BenchmarkViewNormal10K` 的 7%。

## What Changes

- 把校验与行宽测量合并为一次单遍扫描：跳过 CSI 序列计宽（ANSI 序列宽 0），连续可打印 ASCII 字节直接计数，遇到非 ASCII 字节再按该行剩余部分委托 `strWidth`；同时跟踪 SGR 是否在行尾保持打开、是否出现制表/回车/其他控制字符、任意行是否超宽。扫描结果返回各行宽度，拼装时直接使用，不再二次测量。
- 行为保持不变，输出与 `stylePanelBorder.Width(innerW).Height(innerH).Render(content)` 逐字节一致。

## Capabilities

无行为变化，纯实现优化；不新增或修改行为规格。

## Impact

- 代码：`internal/tui/render.go`
- 不受影响：所有渲染输出（golden 快照逐字节一致）
