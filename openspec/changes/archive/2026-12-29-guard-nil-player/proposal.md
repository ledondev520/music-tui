# Proposal

## Why

`TestCleanupCancelsScan` 等测试用 `&App{}`（无 player）构造 App；`Cleanup() -> saveSession()` 直接调用 `a.player.Position()`，在 `st != nil` 且 `player == nil` 时会 panic。生产路径 `main.go` 总会初始化 player，但渲染/歌词路径已有 nil player 守卫，而 `saveSession`、`adjustVolume`、`cmdTogglePause`、`actionMediaStop` 等仍未统一防护，测试和未来离屏路径容易踩坑。

## What Changes

- `saveSession`：`a.player == nil` 时按 position=0、state=Stopped 处理，不写 `last_position_ms`。
- `adjustVolume`：`a.player == nil` 时只更新 `a.volume`。
- `cmdTogglePause`、`actionMediaStop`：player 为 nil 时安全 no-op/仅清状态。
- 新增测试：`&App{st: ...}` 调用 `Cleanup()`、`adjustVolume` 不 panic 且状态正确。

## Capabilities

无（内部健壮性，不改变有 player 时的行为）。

## Impact

- `internal/tui/app.go`、`actions_settings.go`、`actions_playback.go`、`keys.go` 与新增测试。
