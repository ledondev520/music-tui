# Proposal: perf-search-match

## Why

`BenchmarkApplyFilter10K/Prefix` 约 1.39ms/op；profile 显示 67% 在 `TrackMatchesTokens`，其中 `IsASCII` 占 11%（每个 token、每首曲目重复判断 query 是否 ASCII——其实 `TokenASCIIFlags` 已预计算）、`ContainsFoldPre` 37%（`DisplayTitle()` 每次调用都走 `SanitizeDisplayText` 扫描）、`TrackMatchesQueryPre` 53%。属于纯实现优化，搜索语义不变。

## What Changes

- `TrackMatchesTokens` 在 `ascii` 切片已提供时直接使用预计算标志（不再调用 `IsASCII(tok.Term)`；当前实现 len 不匹配时逐 token 回退 `IsASCII`，但当 `len(ascii) == len(tokens)` 时每 token 仍分支判断 `i < len(ascii)`——改为快速路径整段使用 `ascii[i]`；仅在 `len(ascii) != len(tokens)` 时计算一次回退标志切片或 `IsASCII(tok.Term)`）。
- `ContainsFoldPre` 对 ASCII query 且 ASCII haystack 的路径：使用 `strings.ToLower` 之外已是最优；优化点在 `DisplayTitle`：`TrackMatchesQueryPre` 的 default / title 分支每次对同一首曲目多次调用 `DisplayTitle()`（default 分支 title 一次，DisplayTitle 内部 `SanitizeDisplayText` 扫描标题两遍：一次 ASCII 检查一次去空格），且 default 分支在 title 不匹配后继续匹配 artist 等。改为先在 `TrackMatchesTokens` 外预计算每首曲目的 `DisplayTitle` 一次？——`selectTrackIndices` 等调用方按 Track 值迭代，不宜改变公共 API。更简单：`Track.DisplayTitle` 的 `SanitizeDisplayText` 对已是普通文本的快速路径可内联（已在 track.go 实现 ASCII 快路径）。profile 中 `SanitizeDisplayText` 7.7% 来自 `DisplayTitle` + `Format` 等。
- 真正的廉价值得优化：`TrackMatchesTokens` 内联预计算路径；`TrackMatchesQueryPre` 中 `DisplayTitle()` 结果被 `default` 分支的两处调用复用（`title := t.DisplayTitle()` 只算一次）；`Format()` 在 FileFormat 非空时已是 O(1)；`TrackMatchesQueryPre` 中 `ContainsFoldPre` 对 `q` 很短（如单字节）时已走 `IndexByte` 路径。
- 另在 `selectTrackIndices`/`selectDrilldownIndices` 内层循环里避免 `trackMatchesTokens` 的小函数调用开销：直接内联 cycle（go compiler 会内联部分）。以 benchmark 实测为准，保留有效改动。

## Impact

- `internal/library/search.go`、`internal/tui/search.go`（如需要）。
