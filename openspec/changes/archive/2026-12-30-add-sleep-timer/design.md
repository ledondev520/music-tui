# Design

## 周期与状态

- `sleepTimerPresets = []time.Duration{0, 15m, 30m, 60m}`（0 = 关闭）。
- `cycleSleepTimer()`：保存 `sleepPresetIdx int`（0..3），每次 `(idx+1) % 4`；`sleepEnd = now + preset`（0 时清零）。取消（`T`）也把 `sleepPresetIdx` 清零。
- `checkSleepTimer(now)`：`sleepEnd` 非零且 `!now.Before(sleepEnd)` 时清空状态；若 `player != nil && player.State() == audio.StatePlaying` 调用 `player.Pause()`；设置 `statusMsg = T("sleep_timer_done")` 并 2 秒过期。
- 不在 `playResultMsg` 清除（跨曲目保留）；`playbackEndedMsg` 与 `actionMediaStop` 调用 `clearSleepTimer()`（静默清除）；退出不持久化。

## 倒计时 chip

- `formatSleepRemaining(d)`：`d <= 0` → `"0m"`；否则向上取整分钟：`fmt.Sprintf("%dm", int((d+time.Minute-1)/time.Minute))`。
- `sleepTimerChipText(now)`：未启用返回 ""；否则 `" " + fmt.Sprintf(T("sleep_timer_chip"), formatSleepRemaining(a.sleepEnd.Sub(now))) + " "`。
- 渲染顺序：state / retro / chip / queue / offset / sleep / 动态状态消息。`renderStatusBar` 与 `renderStatusBarQuantized` 同步把 `sleepW` 计入 `baseW`/`prefixW`；窄终端保护：先按既有规则丢弃 offset，若仍超宽再丢弃 sleep chip，并重算消息预算，保证结果宽度 ≤ `a.W`。
- 渲染用 `time.Now()` 读取剩余时间，每 500ms tick 重绘自然刷新。
- 实现：`formatSleepRemaining` 向上取整分钟；`sleepTimerChip` 返回带两侧空格的 `Sleep Nm` / `睡眠 Nm`；`sleepTimerActive` 判断 `sleepEnd` 非零。

## 键位

- `actionSleepTimer ActionID = "playback.sleep_timer"`，`t`，scopeGlobal，LabelKey `hint_sleep`，DescKey `action_sleep_timer`，groupPlayback。
- `actionSleepCancel ActionID = "playback.sleep_cancel"`，`T`，scopeGlobal，LabelKey `hint_sleep`，DescKey `action_sleep_cancel`，groupPlayback。
- 文本输入/浮层模态规则沿用：输入框中的 `t` 写入文本，不触发动作。
- 帮助浮层与 README 键位表由注册表生成，需 `go generate ./...` 与 `-update-golden`。
