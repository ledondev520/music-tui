## Why

`saveSession` 写入 `volume` 时用 `strconv.FormatFloat(a.volume, 'f', 4, 64)`，而 `NewApp` 恢复音量时把 `<= 0` 的音量视为「未设置」回退到 1.0。用户在静音状态（`volume == 0`，`M` 键或音量降到 0）退出后，下次启动音量变为 1.0，静音状态丢失——与「会话恢复：退出后再次打开自动恢复音量」的预期不符，也与成熟播放器静音后重启保持静音（或至少保持 0）的习惯不一致。

## What Changes

- 区分「会话中未设置音量」（`sess == nil` 或 `sess.Volume < 0` 哨兵）与「显式音量为 0」：`loadSession` 无 `volume` 键时仍返回 1.0，有 `volume=0` 时返回 0；`NewApp` 仅当 `sess.Volume < 0` 时回退 1.0。
- `SessionState` 字段注释注明 0 为合法静音值；`cmd/music-tui` 与 `tui` 测试补充 `volume=0` 恢复为 0 的断言。
- 更新 `settings-session` 规格「会话恢复/持久化」提及静音状态恢复。

## Capabilities

- `settings-session`：会话恢复保留静音（音量为 0）状态。

## Impact

- 文件：`internal/tui/state.go`、`internal/tui/new_app.go`、`internal/tui/new_app_test.go`、`cmd/music-tui/main.go`（若需默认哨兵）、`cmd/music-tui/main_test.go`、`openspec/specs/settings-session/spec.md`（通过 delta）。
- 不受影响：正常音量恢复、静音切换（`preMuteVolume`）、播放器音量映射。
