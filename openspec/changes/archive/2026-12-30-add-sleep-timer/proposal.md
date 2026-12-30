# Proposal: add-sleep-timer

## Why

听歌入睡或需要定时停止播放时，用户只能手动按暂停。成熟播放器（Spotify、foobar2000、VLC、Plexamp）都提供睡眠定时：设定 N 分钟后自动暂停。本项目已有 500ms 的 `tickMsg` 心跳与状态栏持久徽标模式（歌词偏移徽标），可以低成本地加入不依赖后台协程的绝对时间点睡眠定时。

## What Changes

- 新增两个全局动作：`playback.sleep_timer`（`t`）在 关闭 → 15 分钟 → 30 分钟 → 60 分钟 → 关闭 之间循环并在状态栏显示本地化瞬态提示（2 秒）；`playback.sleep_cancel`（`T`）立即取消定时并提示。
- 状态：`App.sleepEnd time.Time` 保存绝对截止时间，不启动额外 goroutine / `tea.Tick`；既有 `tickMsg` 处理中检查到期，到期时清除定时、暂停正在播放的曲目（保留当前曲目与播放位置）、显示本地化瞬态提示。
- 状态栏在歌词偏移徽标之后追加常驻倒计时 chip（如 `Sleep 14m` / `睡眠 14m`，剩余时间向上取整到分钟）；无色 Ascii 与彩色 profile 一致；直接路径与 quantized 路径同步计算宽度预算，窄终端先丢弃偏移徽标再丢弃睡眠 chip，绝不超出终端宽度。
- 定时跨曲目保留（切歌不清除），会话结束（`playbackEndedMsg`）与 `global.media_stop` 清除；不写入会话持久化，重启后不恢复。
- 键位注册表新增全局绑定 `t` / `T`，帮助浮层与 README 生成键位表随之更新。
- 规格：`playback-control` 新增「睡眠定时」需求；`keybinding-system` 新增「睡眠定时键位」需求。

### Non-Goals

- 不做自定义分钟输入、不在退出时保存定时、不新增设置面板字段。
- 不改变播放/暂停、切歌与既有状态提示行为。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `playback-control`: 睡眠定时循环、到期暂停、倒计时 chip 与清理。
- `keybinding-system`: `t` / `T` 全局绑定与模态输入透传。

## Impact

- `internal/tui/sleep_timer.go`: 周期表、`cycleSleepTimer`、`cancelSleepTimer`、`checkSleepTimer`、`formatSleepRemaining`、`sleepTimerChipText`、`sleepTimerChipVisible`。
- `internal/tui/app.go`: `sleepEnd time.Time` 字段；`internal/tui/state.go`（若需要）。
- `internal/tui/keymap.go`: `actionSleepTimer` / `actionSleepCancel` 绑定；`keys.go` `globalAction` 分派；`update.go` `tickMsg` 检查到期、`playbackEndedMsg` 清除；`media_stop` 清除。
- `internal/tui/render_statusbar.go`: 直接与 quantized 路径追加睡眠 chip 与宽度保护。
- `internal/tui/i18n.go`: 中英文案；`README.md` 功能表与生成键位表；CHANGELOG。
- 测试：`internal/tui/sleep_timer_test.go`；刷新帮助 golden。
