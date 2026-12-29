## Why

`applyFilter` 在下钻视图中每次都复制一份过滤后的曲目切片 `source`（`library.Track` 为 13 字段结构体），再对 `selectTrackIndices` 的结果建立整库的 `id → 位置` 映射表并重映射。每输入一个搜索字符都要做一次 O(N) 的结构体拷贝和整库 map 构建，与下钻子集大小无关。

## What Changes

- 下钻分支不再复制曲目切片，也不构建整库映射表：新增 `selectDrilldownIndices` 直接按 `tracks` 原位置扫描并复用下钻 ID 集合与搜索/格式偏好规则，输出直接是 `a.tracks` 的位置索引。
- 新增 10K 曲库下钻过滤基准测试 `BenchmarkApplyFilterDrilldown10K`。

## Capabilities

无行为变化，纯实现优化；不新增或修改行为规格。

## Impact

- 代码：`internal/tui/actions_filter.go`、`internal/tui/search.go`、`internal/tui/perf_bench_test.go`
- 不受影响：搜索结果顺序、格式偏好语义、其他路径
