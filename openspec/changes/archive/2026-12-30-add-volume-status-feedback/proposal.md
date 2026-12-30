## Why

音量调节（`+`/`-`、媒体键 F11/F12）和静音切换（`M`）目前只更新播放器
音量，界面上的唯一反馈是右侧迷你播放器控制条里的音量图标与百分比；
当右侧面板已折叠（`\`）或处于全屏/浮层时，用户按键后看不到任何数值
反馈。参考成熟播放器（ncmpcpp、cmus、mpv）都会在调整音量时短暂显示
新的音量百分比。状态栏已有 2 秒瞬态提示机制（`statusMsg` + 过期 tick），
接入成本低且与现有歌词偏移/队列提示一致。

## What Changes

- 音量上下调节后，在状态栏显示本地化瞬态提示，如 `Volume 80%` /
  `Volume 100%+`（静音时为 `Muted` 或 `Volume 0%`）。
- 静音切换后显示 `Muted` 或恢复后的音量百分比。
- 提示使用 2 秒自动过期，与其它瞬态提示一致。
- 新增 i18n 文案键（中英文）并更新 `playback-control` 规格。

## Capabilities

- `playback-control`：音量调节与静音切换在状态栏给出瞬态反馈。

## Impact

- 文件：`internal/tui/actions_settings.go`、`internal/tui/i18n.go`、
  `internal/tui/keys.go`（媒体音量键走同一 `adjustVolume` 自动获得反馈）、
  新测试 `internal/tui/volume_status_test.go`。
- 现有测试 `actions_unit_test.go` 只断言 `a.volume`，不受影响；无 golden
  变化（提示只在按键后出现，测试 app 无状态消息）。
