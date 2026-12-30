# Proposal: fast-filter-index

## Why

`BenchmarkApplyFilter10K/Empty` 约 0.55–0.65 ms/op、437 KB/op、35 allocs/op，pprof 显示 65% 时间耗在 `rebuildFilteredPos` 重建 `map[string]int`（`mapassign_faststr` + GC 扫描）。每次 `applyFilter`（包括无过滤的空查询、格式偏好切换、排序/偏好变化）都会为 10k 曲目重新堆分配并填充一张 ID→位置哈希表，而触发它的事件（输入搜索词、切换格式偏好）是高频交互。同一阶段 `containsFoldPre` 对每首曲目逐字节做大小写折叠扫描，`strings.IndexByte` 式首字节查找无法利用 SIMD 扫描 ASCII。纯实现优化，无行为变化。

## What Changes

- `rebuildFilteredPos`：识别 `filteredIdxs` 为恒等序列（未过滤视图）时不再构建 `posByID`，`filteredPos` 直接返回 `trackPos(id)`；其余情况复用已有 map 并 `clear` 后重填，避免每次重建重新分配哈希桶。
- `containsFoldPre`：ASCII 查询与 ASCII 字段先用 `strings.IndexByte` 定位首字节的大小写两种形式，再用逐字节比较校验其余字符；仅当字段完全非 ASCII 时需要大小写折叠路径，结果与旧实现逐字节一致（新增 fuzz/表驱动等价测试）。
- 规格：纯实现优化、无行为变化（`skip_specs: true`）。

### Non-Goals

- 不改变任何搜索语义、排序、格式偏好行为或对外 API。
- 不修改版本号。

## Impact

- `internal/tui/filter_index.go`：`rebuildFilteredPos`、`filteredPos`、恒等序列判断。
- `internal/tui/search.go`：`containsFoldPre` ASCII 快路径。
- 测试：`internal/tui/filter_index_fast_test.go`；基准对比 `BenchmarkApplyFilter10K` 与 `BenchmarkSelectTrackIndices10K`。
