## Why

`renderGroupList` 在每个渲染帧为计算右侧计数列宽遍历当前视图的全部专辑/艺术家分组，对每个分组执行 `fmt.Sprintf(T("library_count"), len(g.IDs))` 并测宽。上一轮把右侧列宽从固定 10 列改为按内容宽度排版后，在大曲库（例如 10k 专辑分组）下每帧产生与分组数同量级的分配与格式化，且这段开销与屏幕实际可见行数无关。列表渲染应只与可见行数相关。

## What Changes

- `rebuildGroups` 重建分组时同时记录当前视图分组的最大曲目数（专辑、艺术家各一份），供渲染直接读取。
- `renderGroupList` 计算右侧计数列宽时用「本地化计数模板中 `%d` 前/后缀的显示宽度 + 最大曲目数的十进制位数」计算，不再对每个分组格式化字符串；模板异常（非单一 `%d`）时回退到原逐分组计算，保证行为一致。
- 可见行仍按原逻辑格式化计数文本；布局、宽度、文案与语言切换行为不变。

## Capabilities

无行为契约变化（纯内部渲染性能优化），标记 `skip_specs`。

## Impact

- 代码：`internal/tui/groups.go`、`internal/tui/state.go`、`internal/tui/render_tab_groups.go`、`internal/tui/width_test.go`、`internal/tui/perf_bench_test.go`
- 新增 `BenchmarkRenderGroupList10K`：10k 专辑分组渲染由约 1.8ms / 10826 次分配降至约 0.34ms / 826 次分配。
