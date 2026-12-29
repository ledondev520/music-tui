## Why

`internal/store` 覆盖率 68.9%，其中 XDG 目录解析（`DataDir` / `CoverCacheDir` / `LyricsCacheDir`）、`TrackID`、`TrackMtime`、`SetSettings` 与 `Open` 错误路径为 0% 或低覆盖；这些是命令行入口与缓存路径的基础设施，缺少往返与回退测试。

## What Changes

- 新增 `internal/store/paths_test.go` 覆盖：`XDG_DATA_HOME` / `XDG_CACHE_HOME` 显式值与默认 `~/.local/share` / `~/.cache` 回退（通过 `t.Setenv("HOME", tempdir)`）；目录自动创建；`TrackID` 稳定且 16 位十六进制；`TrackMtime` 命中/缺失；`SetSettings` 批量写入往返；`Open` 路径为目录时报错。
- 不改生产代码（若发现错误按需修复并在 change 中说明）。

## Capabilities

- 无行为变化；`skip_specs: true`。

## Impact

- 文件：新增 `internal/store/paths_test.go`。
