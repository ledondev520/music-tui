## ADDED Requirements

### Requirement: 删除歌单确认锁定目标

歌单删除确认浮层 SHALL 锁定打开确认时选中的歌单：浮层显示该歌单名称，确认动作删除该歌单；浮层打开期间歌单列表刷新或光标变化 SHALL NOT 改变删除目标；取消动作不删除任何歌单。

#### Scenario: 浮层打开后列表变化

- **WHEN** 用户在歌单 A 上触发 `playlist.delete` 打开确认浮层，随后歌单列表刷新使光标指向歌单 B，用户按 Enter 确认
- **THEN** 被删除的是歌单 A 而不是歌单 B
- **AND** 确认浮层显示的名称始终为歌单 A

#### Scenario: 取消删除

- **WHEN** 确认浮层显示时用户按 Esc
- **THEN** 没有任何歌单被删除且浮层关闭
