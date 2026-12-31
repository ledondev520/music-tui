## Context

`buildMiniPlayerContentDirect` / `buildFullPlayerContentDirect` / 旧版 `buildMiniPlayerContentLegacy` / `buildFullPlayerContentLegacy` 都调用 `writeCenteredBlock(&content, cover, w)` 把 `getCoverArt(...)` 返回的多行封面块居中放入面板内容宽度 `w`。`cover` 已按 (track, outerCols, profile) 缓存于 `App.coverRendered`，但居中后的字符串每次渲染都会重新测量。

## Decisions

- 新增 `centerBlockCache{src string, width int, profile int, out string}` 字段在 `App` 上。由于 `coverRendered` 在切歌/改尺寸/改图标集时会被置空或替换，缓存键用 `(src 指针 + len(src) + width + profile)`；Go 字符串比较会先比较数据指针与长度，命中时为 O(1)。
- 新增 `centeredCachedBlock(block string, w int) string` 返回居中结果（保持 `writeCenteredBlock` 的语义与回退路径：包含 `\t\r`、`widest > w` 或块内容不变时直接返回原串或走 `writeCenterLines` 回退，且不缓存回退结果）。
- 调用点把 `writeCenteredBlock(&content, cover, w)` 替换为 `content.WriteString(a.centeredCachedBlock(cover, w))`。
- 关键不变量：`centeredCachedBlock(cover, w)` 与从空 builder 调用 `writeCenteredBlock` 的输出必须逐字节一致，用等价测试覆盖多 profile / 宽度 / 宽字符 / 空封面 / 含控制字符封面。

## 文档职责

`CHANGELOG.md` 记录性能优化；`ARCHITECTURE.md` 不需改动（未改变状态所有权）。
