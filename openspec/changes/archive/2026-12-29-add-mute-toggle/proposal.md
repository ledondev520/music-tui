## Why

成熟音乐播放器都提供一键静音（如 Spotify、cmus、ncmpcpp 的静音键或静音切换）：当前音量只能以 0.1 步长逐次调节，降到 0 再恢复需要多次按键，且无法一次还原之前的音量。键位表 `M` 尚未占用。

## What Changes

- 新增全局动作 `playback.mute`，绑定键 `M`（全局 scope）。
- 触发时若当前音量大于 0：记住当前音量并把音量设为 0（播放器显示静音图标）；再次触发恢复记住的音量；若静音前音量本就为 0，恢复为默认 1.0。
- 静音/恢复复用现有音量显示与播放器 `SetVolume` 路径；不新增持久化键，退出会话仍按既有 `volume` 键保存。
- 更新 `playback-control` 规格、键位帮助/README 生成表与 golden。

## Capabilities

- `playback-control`：新增「静音切换」需求。

## Impact

- 文件：`internal/tui/model.go`（或 `state.go`）、`actions_settings.go`、`keys.go`、`keymap.go`、`i18n.go`，README 生成块与 help golden。
- 不受影响：音量步进、媒体键 F11/F12、格式偏好与歌单。
