## ADDED Requirements

### Requirement: 分组视图整组入队与播放键位

键位注册表 SHALL 在分组视图作用域把 `library.queue_group_append` 绑定到 `I`、把 `library.queue_group_play_next` 绑定到 `H`、把 `library.play_group` 绑定到 `P`；本地曲库曲目层与歌单作用域 SHALL NOT 把这些键解析为分组动作（歌单列表仍解析为对应的歌单整单动作）。帮助浮层与 README 生成键位表 SHALL 列出这些绑定。

#### Scenario: 分组视图按 I 整组入队

- **WHEN** 用户在专辑视图按 `I`
- **THEN** 解析为 `library.queue_group_append`

#### Scenario: 分组视图按 P 播放整组

- **WHEN** 用户在艺术家视图按 `P`
- **THEN** 解析为 `library.play_group`

#### Scenario: 歌单列表键位不受影响

- **WHEN** 用户在歌单列表层按 `P`
- **THEN** 解析为 `playlist.play`
