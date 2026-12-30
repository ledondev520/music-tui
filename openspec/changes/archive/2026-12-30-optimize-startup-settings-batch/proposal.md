## Why

启动路径上，`NewApp` 依次调用 `applyGlobalPrefs` 和
`restorePreferences`，两者对 `settings` 表逐键执行 `GetSetting`（每键一次
SQL 查询，合计约 12+ 次往返），其中 `restorePreferences` 还会在
Playlists Tab 下额外查询 3~4 个键。首次渲染必须等这些查询完成。把它们
合并为一条 `IN (...)` 批量查询可以显著减少启动时的 SQLite 往返。

## What Changes

- `store.Store` 新增 `GetSettings(keys ...string) (map[string]string, error)`：
  空键列表返回空 map；否则用单条参数化 `IN` 查询取回所有存在的键，缺失键
  不出现在结果里。
- `applyGlobalPrefs` 与 `restorePreferences` 在 `NewApp` 中共享一次
  `GetSettings` 结果（`applyGlobalPrefs` 改为接收该 map，或新增
  `prefs` 结构字段）。为保持函数签名稳定与测试可读，新增
  `loadStartupSettings(st)` 返回所需键的 map，两个函数接受 `get func(string) string`。
- 新增 `TestGetSettings`：空列表、存在/缺失键、重复键与批量写后读取。

## Capabilities

无行为变化；纯启动性能优化（`skip_specs: true`）。

## Impact

- `internal/store/db.go`：新增 `GetSettings`。
- `internal/tui/new_app.go`：`applyGlobalPrefs`、`restorePreferences`、
  `settingNonNegativeInt` 改为基于批量读取。
- 测试：`internal/store/paths_test.go` 或新文件；`internal/tui/new_app_test.go` 保持通过。
