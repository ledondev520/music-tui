## Why

`cmd/music-tui` 的 `loadSession` 通过闭包 `get` 对每个会话键单独调用
`st.GetSetting`，且 `main` 在打开数据库后还单独读一次 `music_dir`。
启动时这些查询共 4~10 次 SQLite 往返。刚引入的 `Store.GetSettings`
可把会话恢复相关的键一次取回。

## What Changes

- `loadSession` 用一次 `st.GetSettings(...)` 批量读取 `last_track_id`、
  `last_position_ms`、`was_playing`、`volume`、`play_mode`、`retro_idx`、
  `chip8_options`；解析与默认值逻辑保持不变（含空会话早返回路径）。
- `main` 将 `KeyMusicDir` 读取保留原样（单键，非热路径且在其他调用前）。

## Capabilities

无行为变化；纯启动路径优化（`skip_specs: true`）。

## Impact

- `cmd/music-tui/main.go`：`loadSession` 改用 `GetSettings`（读取失败时
  回退为空 map，行为与原 `_` 忽略错误一致）。
- 现有 `main_test.go` 的 `TestLoadSession*` 无需改动即应通过。
