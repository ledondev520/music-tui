## Why

上一轮 `guard-nil-player` 只覆盖了 `saveSession`、`adjustVolume`、`cmdTogglePause`、`actionMediaStop`。其余 Cmd 闭包仍直接解引用 `a.player`：

- `cmdQuit`（keys.go）在 player 为 nil 时 `a.player.Stop()` panic；
- `cmdPlayTrackValue` / `cmdRestoreSession` / `cmdSeek` / `cmdSeekAndResume` 的 Cmd 闭包调用 `a.player.*`；
- `cmdToggleChip` 与 `Update(chip8DoneMsg)` 直接调用 `a.player.Position()` / `CrossfadeTo`。

测试或任何无音频设备的离屏路径触发上述动作会崩溃。

## What Changes

- `cmdQuit`：player 为 nil 时跳过 Stop。
- `cmdPlayTrackValue`、`cmdSeek`、`cmdSeekAndResume`：Cmd 仍可构造（调用方依赖非 nil），执行时 player 为 nil 则返回 `noopMsg`；`cmdRestoreSession` 在 player 为 nil 时直接返回 nil。
- `cmdToggleChip` 及 `chip8DoneMsg` 处理：player 为 nil 时不进入交叉淡入并保持安全。
- 新增 `stopPlayer` 复用 Stop 守卫；新增测试 `TestNilPlayerCommandsAreSafe` 覆盖上述全部动作。

## Impact

- 能力：`playback-control` / `audio-effects` 契约不变（player 为 nil 不是生产状态）；`skip_specs: true`。
- 文件：`internal/tui/actions_playback.go`、`actions_chip.go`、`keys.go`、`update.go` 与测试。
