## Why

`internal/audio/player.go` 中 `CrossfadeToSource`（8-bit 模式切入/切回原曲使用）新建 `effects.Volume` 时固定写入 `Silent: false`，淡入结束后只恢复 `Volume` 数值而不会恢复 `Silent`。当用户把音量调到 0（静音）后触发 `playback.chip` 或切回原曲，淡入完成后的音频流会以 `volumeDB(0) = -3 dB` 而非静音播放，静音状态被意外破坏；而正常 `playAt` 创建流时会正确设置 `Silent: p.volume == 0`。

## What Changes

- 新增 `newCrossfadeVolume(streamer, volume)` 构造淡入前的新 `effects.Volume`：初始增益 `-10 dB`，`Silent` 与当前音量是否为 0 一致。
- `CrossfadeToSource` 在 `p.mu` 锁内读取 `muted := p.volume == 0`，使用该构造器创建新流，并在淡入结束仍保持与静音状态一致。
- 新增 `internal/audio` 测试：静音（0）与正常音量（1.0）下构造的新流 `Silent` 与初始/目标增益正确。
- 更新 `audio-effects` 规格「8-bit 模式切换」，补充静音状态下淡入淡出不解除静音的场景。

## Capabilities

- `audio-effects`：8-bit 模式切入/切回原曲的淡入淡出不得破坏当前静音状态。

## Impact

- 文件：`internal/audio/player.go`、`internal/audio/player_state_test.go`（或新测试文件）。
- 不受影响：淡出/淡入时长与步进、音量调节、正常播放路径。
