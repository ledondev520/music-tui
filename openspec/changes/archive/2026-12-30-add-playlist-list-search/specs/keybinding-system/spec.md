## ADDED Requirements

### Requirement: 歌单列表层级搜索绑定

键位注册表 SHALL 在歌单列表层作用域（playlist.list）把 `library.search` 绑定到 `/`；当列表过滤可见时该作用域的 Esc SHALL 解析为 `library.clear_filter`，否则 Esc SHALL 保持既有行为。帮助浮层与 README 生成表 SHALL 列出该绑定。

#### Scenario: 歌单列表按斜杠搜索

- **WHEN** 用户在歌单列表层按 `/`
- **THEN** 触发 `library.search` 并打开搜索输入

#### Scenario: 过滤可见时 Esc 清除

- **WHEN** 歌单列表层过滤生效且用户按 `Esc`
- **THEN** 解析为 `library.clear_filter`
- **AND** 过滤清空

#### Scenario: 无过滤时 Esc 不误清

- **WHEN** 歌单列表层无过滤且用户按 `Esc`
- **THEN** 不解析为 `library.clear_filter`
