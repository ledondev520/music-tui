# Proposal: add-seek-status-feedback

## Why

音量、播放模式、Lo-Fi 切换、歌词偏移调整都有状态栏瞬态提示，但 `<` / `>` 快进快退（`playback.seek_back` / `playback.seek_forward`）完全无反馈：用户按键后只能从进度条数字判断是否生效、是否已到边界。为快进快退增加与其它瞬态反馈一致的状态栏提示。

## What Changes

- `cmdSeek(delta)` 成功后返回携带新播放位置的消息（`seekDoneMsg{pos, dur}`），`Update` 收到后设置本地化瞬态提示（2 秒自动清除）：`formatSeekStatus(pos, dur)` 复用既有 `mm:ss / mm:ss` 时间对格式（`T("seek_status")` 模板，如 `Seek 0:15 / 3:20` / `快进到 0:15 / 3:20`）。
- 无播放器时不提示；目标位置未变化（已在 0 触发快退或已在结尾触发快进）仍显示当前位置提示，让用户确认已到边界。
- 状态栏宽度预算、Ascii 纯文本与既有瞬态机制沿用，不改渲染代码。
- 规格：`playback-control` 修改「进度跳转」需求补充瞬态提示场景。

### Non-Goals

- 不改变快进步长（5 秒）、边界夹紧或按键绑定。
- 不对歌词偏移/音量等既有提示做调整。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `playback-control`: 进度跳转状态提示。

## Impact

- `internal/tui/actions_playback.go`: `seekDoneMsg`、`cmdSeek` 返回消息；`internal/tui/update.go`: 处理消息并设置 `statusMsg`；`internal/tui/i18n.go`: `seek_status` 中英文案。
- 测试：`internal/tui/seek_feedback_test.go`（命令消息、状态栏文本、边界、nil player）；CHANGELOG。
