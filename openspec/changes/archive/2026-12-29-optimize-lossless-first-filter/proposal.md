# Proposal

## Why

`BenchmarkApplyFilter10K/LosslessFirst` 约 8.6ms、80,070 allocs/op：`applyFormatPreference` 与 `applyFormatPreferenceIndices` 的 lossless-first 分支对每条曲目计算两次 `formatDedupKey`（带 3 次 `strings.ToLower`），并用 `map[int]bool` 收集胜者。分组重建是切格式偏好/加载库时的交互路径，可优化到一次 key 计算。

## What Changes

- 两份函数改为各自单次遍历计算 dedup key，胜者用 `[]bool` 标记，按原顺序输出；输出与现实现完全一致。
- 不改行为；新增等价性测试与基准对比。

## Capabilities

无。

## Impact

- `internal/tui/actions_filter.go` 与测试。
