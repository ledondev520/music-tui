# Design

## 消息流

- `type seekDoneMsg struct { pos, dur time.Duration }` 定义在 `actions_playback.go`（与其它播放命令消息同处）。
- `cmdSeek` 在 `player.Seek(target)` 之后返回 `seekDoneMsg{pos: target, dur: dur}`；`player == nil` 时仍返回 `noopMsg`（既有测试 `TestNilPlayerCommandsAreSafe` 依赖）。`Seek` 返回错误时同样显示目标位置提示（player 保持原位置，但提示不会误导到错误值：使用 `player.Position()` 重新读取夹紧后的位置即可；实际实现为若 `Seek` 出错则返回 `seekDoneMsg{pos: a.player.Position(), dur: dur}`）。
- `Update` 的 `case seekDoneMsg:` 设置 `a.statusMsg = formatSeekStatus(msg.pos, msg.dur)`，`statusMsgExpiry = now + statusMsgDuration`。

## 文案与格式

- `i18n` 新增 `"seek_status": "Seeked to %s"` / `"已定位到 %s"`；`formatSeekStatus(pos, dur)` 返回 `fmt.Sprintf(T("seek_status"), formatTimePair(pos, dur))`。
- 复用的 `formatTimePair` 已输出 `mm:ss / mm:ss`（见 `render.go` `formatTimePair`），不新增时间格式化逻辑。

## 文档

- 规格 `playback-control` 修改「进度跳转」并保留原场景；CHANGELOG。
