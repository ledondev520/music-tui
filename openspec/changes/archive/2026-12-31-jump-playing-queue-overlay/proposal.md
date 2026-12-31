# Proposal: jump-playing-queue-overlay

## Why

列表视图已有 `c`（`nav.jump_playing`，跳到正在播放的曲目），但队列浮层与最近播放/最常播放浮层不支持：队列很长时想知道「现在播的曲目在队列中的位置」只能滚动查找。队列浮层与两个历史浮层作为同级的可滚动列表应共享同一导航动作。

## What Changes

- `nav.jump_playing`（`c`）绑定扩展到队列浮层作用域（`overlay.queue`）：光标跳到队列中正在播放的曲目（缺失/过滤态按显示行定位）；当前播放曲目不在队列（或列表）或当前无播放曲目时显示本地化提示且光标不动。
- 同时扩展到最近播放（`overlay.recent`）和最常播放（`overlay.top_played`）浮层作用域：光标跳到当前播放曲目所在行（过滤态下定位显示行），无播放或不在此列表时保持原提示。
- 规格：`keybinding-system` 新增「浮层跳到正在播放键位」需求；`playback-queue` 的「队列面板」需求与 `playback-history` 的浮层需求补充该动作（复制原需求与场景）。

## Capabilities

- `keybinding-system`
- `playback-queue`
- `playback-history`

## Impact

- `internal/tui/keymap.go`（`nav.jump_playing` scopes 增加三个浮层作用域）、`queue.go`、`recent.go`、`top_played.go` 的 action 处理；帮助 golden 与 README 键位表刷新；新增测试。
