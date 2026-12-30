## ADDED Requirements

### Requirement: 队列清空撤销键位

键位注册表 SHALL 在队列浮层作用域（overlay.queue）把 `queue.undo_clear` 绑定到 `u`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。其他作用域 SHALL NOT 解析 `queue.undo_clear` 为队列撤销（歌单曲目层的 `u` 仍为曲目移除撤销）。

#### Scenario: 队列浮层按 u 撤销

- **WHEN** 用户在队列浮层按 `u`
- **THEN** 解析为 `queue.undo_clear`
- **AND** 帮助浮层与 README 键位表列出该绑定

#### Scenario: 歌单曲目层 u 语义不变

- **WHEN** 用户在歌单曲目层按 `u`
- **THEN** 仍解析为 `playlist.undo`
