## Why

`applyFilter()` 每次按键都会调用 `rebuildFilteredPos()`，后者在上一变更中接上了 `rebuildTrackRightColW()`：遍历全曲库为每首曲目执行 `t.Format() + " " + formatDuration(t.Duration)`（后者使用 `fmt.Sprintf`）。10k 曲库下每次空查询过滤产生约 20000 次分配、3.3ms；而过滤变化并不改变曲目集合，右侧列宽只在曲目集合变更时才会变化（`rebuildTrackPos` 已覆盖）。这是上一轮右侧列宽修复引入的性能回退。

## What Changes

- `rebuildFilteredPos()` 仅在右侧列宽缓存尚未初始化（`trackRightColMaxW == 0`）时计算；曲目集合变更路径 `rebuildTrackPos()` 仍无条件重算。
- `rebuildTrackRightColW()` 改为无分配的宽度计算：直接计算「格式宽度 + 1 + mm:ss 宽度」，不再为每首曲目构造字符串或调用 `fmt.Sprintf`。
- 不改变渲染与行为；新增测试验证无分配宽度计算与字符串宽度一致，并记录基准对比。

## Capabilities

无行为契约变化（纯内部性能优化），标记 `skip_specs`。

## Impact

- 代码：`internal/tui/filter_index.go`、`internal/tui/width_test.go`
- 基准：`BenchmarkApplyFilter10K/Empty` 的耗时与分配显著下降。
