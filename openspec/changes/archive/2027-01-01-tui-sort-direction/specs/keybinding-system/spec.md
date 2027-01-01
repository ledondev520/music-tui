## ADDED Requirements

### Requirement: 倒序排序键位

键位注册表 SHALL 在 `local.tracks`、`local.groups` 与 `group` 作用域把 `library.sort_desc` 绑定到 `O`，在队列浮层作用域把 `queue.sort_desc` 绑定到 `O`，在歌单曲目层作用域把 `playlist.sort_desc` 绑定到 `O`；帮助浮层与 README 生成键位表 SHALL 列出这三个绑定。其他作用域 SHALL NOT 把 `O` 解析为这些动作。

#### Scenario: 各作用域解析

- **WHEN** 用户在本地曲目列表按 `O`
- **THEN** 解析为 `library.sort_desc`
- **WHEN** 用户在队列浮层或歌单曲目层按 `O`
- **THEN** 分别解析为 `queue.sort_desc` 与 `playlist.sort_desc`
