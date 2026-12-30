## ADDED Requirements

### Requirement: 最近播放撤销键位

键位注册表 SHALL 在最近播放浮层作用域（overlay.recent 作用域）把 `replay.undo` 绑定到 `u`；其他作用域 SHALL NOT 把该绑定解析为 `replay.undo`（歌单与队列的 `u` 仍解析为各自的撤销动作）。README 生成键位表与帮助浮层 SHALL 列出该绑定。

#### Scenario: 最近播放浮层按 u 撤销

- **WHEN** 用户在最近播放浮层按 `u`
- **THEN** 解析为 `replay.undo`

#### Scenario: 队列浮层键位不受影响

- **WHEN** 用户在队列浮层按 `u`
- **THEN** 解析为 `queue.undo_clear`
