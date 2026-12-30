## Why

与上一轮音量反馈类似：`m` 循环播放模式、`r`/`R` 调节 Lo-Fi 档位时，
界面反馈只体现在迷你播放器控制条图标 / 状态栏窄小的 retro chip；当右侧
面板折叠、全屏或浮层打开时用户看不到模式名或档位名。成熟终端播放器
（ncmpcpp、cmus）在切换播放模式与效果时都会在状态栏给出文字反馈。现有
2 秒瞬态状态栏机制可直接复用。

## What Changes

- 播放模式切换（`playback.mode`）后在状态栏显示本地化的模式名称瞬态提示：
  顺序播放 / 循环播放 / 单曲循环 / 随机播放（中文），英文对应名称。
- Lo-Fi 档位切换（`playback.lofi_up` / `playback.lofi_down`）后显示当前档位
  标签，如 `Retro 344 Hz` / `Retro off`（使用已有 `retroLabel`）。
- 新增中英文 i18n 键并更新 `playback-control` 规格。

## Capabilities

- `playback-control`：播放模式与 Lo-Fi 档位切换在状态栏给出瞬态反馈。

## Impact

- `internal/tui/i18n.go` 新增 `mode_sequential/loop/single/random`、`retro_status`。
- `internal/tui/update.go` 的 `playModeChangedMsg` / `retroChangedMsg` 分支设置
  `statusMsg` + 过期时间。
- 新增 `internal/tui/mode_status_test.go`。
- 无 golden 变化（仅按键后出现）。
