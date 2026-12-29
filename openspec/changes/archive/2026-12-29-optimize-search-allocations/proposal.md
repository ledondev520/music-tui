# Proposal

## Why

`BenchmarkSelectTrackIndices10K/Title` 每次搜索分配 10,001 次（每首曲目至少一次 `strings.ToLower`），`Prefix` 与 `Title` 搜索在 10k 曲库约 1ms+；`trackMatchesQuery` 对每条曲目对多个字段重复分配小写字符串。搜索是每按键触发的交互路径，参考成熟 TUI 音乐播放器（如 ncmpcpp）应在本地曲库上无感响应。

## What Changes

- `trackMatchesQuery` 改为对查询做一次小写化（已由 `parseSearchQuery` 完成），字段匹配使用大小写不敏感的代码点扫描（ASCII 快路径 + Unicode fallback），避免每条目分配。
- 保持匹配语义完全一致：大小写不敏感子串、`s:`/`a:`/`t:`/`f:` 前缀、Unknown Artist 等展示字段回退。
- 补与旧实现等价的表驱动测试，基准对比分配次数。

## Capabilities

无（行为保持）。

## Impact

- `internal/tui/search.go`、`internal/tui/search_test.go`（新增）。
