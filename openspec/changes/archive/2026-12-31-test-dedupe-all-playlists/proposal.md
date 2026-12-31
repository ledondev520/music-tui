# Proposal: 补全 --dedupe-all-playlists 测试

## Why

上一轮 `--dedupe-all-playlists` 实现提交时遗漏了 CLI 测试文件（测试只留在本地未纳入提交）。需要补上解析、帮助、互斥与去重输出测试，覆盖汇总行与最高音质保留语义。

## What Changes

- 在 `cmd/music-tui/main_test.go` 新增 `TestParseArgsDedupeAllPlaylists` 与 `TestRunDedupeAllPlaylists`。
- 不改变生产代码与行为。

## Capabilities

无行为变化；`skip_specs: true`。

## Impact

- 仅 `cmd/music-tui/main_test.go`。
