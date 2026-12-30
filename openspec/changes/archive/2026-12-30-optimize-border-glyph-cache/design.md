## Context

`renderPanelBorder` 快速路径每帧构造：

- `edge("╭" + strings.Repeat("─", innerW) + "╮")` 与底边：对典型 `innerW`（43/53/98 等）重复字符串构造 + 颜色包裹分配。
- `strings.Split(content, "\n")` 为每帧分配行切片底层数组与 `[]string` 头。
- `strings.Repeat(" ", pad)` 对未满行补空格（简单字符串，无分配风险低但每次构造）。

## Solution

- 以 `innerW` 为键缓存两条已着色边框行（`sync.Map` 或带锁 map，读写少但正确性需 race-safe）；获取失败时回退现算。
- 左竖线 `edge("│")` 为常量，可直接包成 `var borderLeftGlyph = ansiStyled("│", surface1, "", false)`（但需在 TrueColor 档位判断下动态？`ansiStyled` 在非 TrueColor 会回退 lipgloss Render——为保证各档位一致，缓存值需在颜色档位确定后生成；项目运行时档位固定，但测试会用 `SetColorProfile` 切换。缓存键可包含 `lipgloss.ColorProfile().Name()`，或仅在 TrueColor 快速路径启用缓存、其他档位继续原路径/每次计算）。
- 简化：单次遍历 content，用 `strings.IndexByte(content[off:], '\n')` 取每行，无需 `strings.Split` 分配；补齐空格用 `strings.Repeat`（可接受）。
- 边框顶/底行：在小容量缓存里按（profile, innerW）保存；提供简单 mutex 保护避免 race。

## Result（预期）

benchmark 分配与耗时下降；golden 不变。
