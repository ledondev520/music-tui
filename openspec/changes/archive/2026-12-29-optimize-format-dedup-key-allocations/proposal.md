## Why

lossless-first 格式偏好下每次过滤/分组重建都会为每条曲目调用 `formatDedupKey`：三次 `strings.ToLower` + 三段拼接，每条曲目产生多次分配（含 `SanitizeDisplayText` 调用）。10k 曲库 `BenchmarkApplyFilter10K/LosslessFirst` 约 5.5ms、4 万次分配，优化后约 3.9ms、1 万次分配。该键仅依赖曲目本身，且对同一曲库重复计算（过滤与 `rebuildGroups`）。

## What Changes

- `formatDedupKey` 改为单次 `strings.Builder` 拼接：固定容量一次 `Grow`，逐段写入并仅对 ASCII 大写做内联小写折叠（非 ASCII 保留 `strings.ToLower` 语义）。语义与现有 `strings.ToLower(DisplayArtist) + "\x00" + strings.ToLower(Album) + "\x00" + strings.ToLower(DisplayTitle)` 完全一致。
- 保持现有 API 与调用点不变；新增等价性测试与基准。

## Capabilities

无行为契约变化（纯内部性能优化），标记 `skip_specs`。

## Impact

- 代码：`internal/tui/actions_filter.go`、`internal/tui/quality_test.go`
- 基准：`BenchmarkApplyFilter10K/LosslessFirst` 分配与耗时下降。
