## ADDED Requirements

### Requirement: 最常播放撤销清空键位

键位注册表 SHALL 在最常播放浮层作用域（overlay.top_played）把 `top_played.undo_clear` 绑定到 `u`；其他作用域 SHALL NOT 把该绑定解析为 `top_played.undo_clear`（队列与最近播放浮层的 `u` 仍解析为各自的撤销动作）。README 生成键位表与帮助浮层 SHALL 列出该绑定。

#### Scenario: 最常播放浮层按 u 撤销

- **WHEN** 用户在最常播放浮层按 `u`
- **THEN** 解析为 `top_played.undo_clear`

#### Scenario: 最近播放浮层键位不受影响

- **WHEN** 用户在最近播放浮层按 `u`
- **THEN** 解析为 `replay.undo`
