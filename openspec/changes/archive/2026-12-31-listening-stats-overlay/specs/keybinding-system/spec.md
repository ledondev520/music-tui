## ADDED Requirements

### Requirement: 收听统计浮层键位

键位注册表 SHALL 在全局作用域把 `library.listening_stats` 绑定到 `8`，并在收听统计浮层作用域把 `listening_stats.close` 绑定到 `Esc`、把 `listening_stats.play_selected` 绑定到 `Enter`、把 `listening_stats.queue_append` 绑定到 `e`、把 `listening_stats.queue_insert_next` 绑定到 `E`；导航键 SHALL 在该作用域解析为导航动作。帮助浮层与 README 生成键位表 SHALL 列出`8` 与浮层键位。

#### Scenario: 全局键解析

- **WHEN** 用户在普通曲目列表按 `8`
- **THEN** 解析为 `library.listening_stats`

#### Scenario: 浮层键解析

- **WHEN** 收听统计浮层打开并按 `e` 或 `Enter`
- **THEN** 分别解析为 `listening_stats.queue_append` 与 `listening_stats.play_selected`
