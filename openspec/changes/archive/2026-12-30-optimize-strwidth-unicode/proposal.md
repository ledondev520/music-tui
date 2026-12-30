## Why

`strWidth` 目前只对纯可打印 ASCII 走快速路径；任何包含非 ASCII 字节的行（曲目行的 `·` 分隔符、边框的 `─│╭╮`、图标集的 Nerd Font 字形、进度条与标题里的 ANSI SGR 序列）都会退回 `ansi.StringWidth`，逐 grapheme 迭代测量整行。profile 中 `strWidth` 合计约占 `BenchmarkViewNormal10K` 的 44%，其中绝大部分是 UI 常用单宽字符与 SGR 序列导致的回退。

## What Changes

- `strWidth` 直接扫描字节：可打印 ASCII 计 1 列；SGR 转义序列（`ESC [ ... m`）跳过不占宽；位于已知单宽区段（方框绘制、块元素、常用标点、箭头、Nerd Font 私有区）的非 ASCII 字符按 UTF-8 单 rune 计 1 列；其余任何控制字符、非 SGR 转义或危险区段（组合符、宽字符、emoji）都回退到 `ansi.StringWidth`，保持与旧实现一致。
- 新增穷举等价性测试覆盖所有放行区段与常见混合文本。

## Capabilities

无行为变化，纯实现优化；不新增或修改行为规格。

## Impact

- 代码：`internal/tui/render.go`、`internal/tui/width_test.go`
- 不受影响：所有渲染输出（golden 快照逐字节一致）
