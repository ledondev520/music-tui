## ADDED Requirements

### Requirement: 浮层倒序排序键位

键位注册表 SHALL 在最近播放浮层作用域把 `replay.sort_desc` 绑定到 `O`，在最常播放浮层作用域把 `top_played.sort_desc` 绑定到 `O`，在重复曲目浮层作用域把 `duplicates.sort_desc` 绑定到 `O`；帮助浮层与 README 生成键位表 SHALL 列出这三个绑定。其他作用域 SHALL NOT 把 `O` 解析为这些动作。

#### Scenario: 浮层作用域解析

- **WHEN** 用户在最近播放浮层、最常播放浮层或重复曲目浮层按 `O`
- **THEN** 分别解析为 `replay.sort_desc`、`top_played.sort_desc` 与 `duplicates.sort_desc`
