## 1. 核心逻辑

- [x] 1.1 `sleep_timer.go`: 周期表、循环/取消/到期检查、剩余时间格式化、chip 文本与可见性；`App.sleepEnd`、`sleepPresetIdx` 字段。
- [x] 1.2 `keymap.go`: `actionSleepTimer` / `actionSleepCancel` 绑定；`keys.go`: `globalAction` 分派；`update.go`: tick 到期检查与结束时清理；`actionMediaStop` 清除。

## 2. 渲染与文案

- [x] 2.1 `render_statusbar.go`: 直接与 quantized 路径追加睡眠 chip、宽度预算与窄终端丢弃保护。
- [x] 2.2 `i18n.go`: 中英文案；`README.md` 功能表；CHANGELOG。

## 3. 测试与归档

- [x] 3.1 `sleep_timer_test.go` 覆盖循环、取消、到期暂停与提示、跨曲目保留、停止清理、chip 文本、窄宽度、Ascii/quantized 一致、输入框透传。
- [x] 3.2 `go generate ./...`、刷新 golden、全套门禁、规格归档。
