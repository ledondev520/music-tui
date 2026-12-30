## ADDED Requirements

### Requirement: 歌单列表复制键位

键位注册表 SHALL 在歌单列表层作用域（playlist.list）把 `playlist.duplicate` 绑定到 `y`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。其他作用域 SHALL NOT 解析 `y` 为歌单复制。

#### Scenario: 歌单列表按 y 复制

- **WHEN** 用户在歌单列表层按 `y`
- **THEN** 解析为 `playlist.duplicate`
- **AND** 帮助浮层与 README 键位表列出该绑定
