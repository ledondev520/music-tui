# Proposal: cache-list-total-duration

## Why

第 384 轮把曲目列表头部总时长接到 `TrackListContext.TotalDuration`，本地与歌单回调每帧都遍历显示列表累加时长。`BenchmarkViewNormal10K` 从约 84µs 退化到约 286µs/帧（CPU profile 63% 落在 `localTrackListCtx.func5` 的求和循环），10k 曲库下每帧重复 O(n) 是明显浪费。总时长只在列表/过滤/曲目集合变化时才会变，应缓存而不是每帧重算。

## What Changes

- 在 `LibraryState` 增加缓存的本地显示列表总时长 `filteredTotalDur time.Duration` 及失效标志 `totalDurDirty bool`；`applyFilter` 末尾重新计算（或标记脏后由 `localTotalDuration()` 惰性计算并缓存）。同样为歌单曲目层增加 `plTotalDur`，在 `applyPlaylistFilter`、`plTracks` 变化路径（`playlistTracksLoadedMsg`、撤销/随机/排序/移动等通过 `plTracks` 赋值处统一走 `recalcPlaylistTotalDur()`）刷新。
- 两个 `TotalDuration` 回调改为返回缓存值：`localTotalDuration()` 在 `totalDurDirty` 时计算并清除脏位；`playlistTotalDuration()` 同理。直接构造测试状态（`testApp` 等直接改 `tracks` 字段后调用 `applyFilter`）仍得到正确值。
- 不改变显示行为（头部文本一致，golden 不变）。纯性能实现优化：`.openspec.yaml` 设 `skip_specs: true`。

## Capabilities

- （无行为变更，跳过 spec delta）

## Impact

- `internal/tui/state.go`、`actions_filter.go`、`playlist_search.go`、`context_local.go`、`context_playlist.go`、`update.go`（如有必要）。
- 新增 `list_total_duration_cache_test.go`；基准 `BenchmarkViewNormal10K` 恢复到约 90µs 量级并记录前后对比。
