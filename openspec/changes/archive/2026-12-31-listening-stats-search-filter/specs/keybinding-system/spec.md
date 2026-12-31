## ADDED Requirements

### Requirement: 收听统计浮层过滤键位

键位注册表 SHALL 在收听统计浮层作用域把 `library.search` 绑定到 `/`、把 `library.clear_filter` 绑定到 `Esc`（仅在过滤生效时优先于关闭）；过滤生效时 `Esc` SHALL 解析为 `library.clear_filter`，否则解析为 `listening_stats.close`。

#### Scenario: 过滤时 Esc 优先清除

- **WHEN** 收听统计浮层过滤生效且用户按 `Esc`
- **THEN** 按键解析为 `library.clear_filter` 而非 `listening_stats.close`

#### Scenario: 斜杠打开搜索

- **WHEN** 收听统计浮层打开且用户按 `/`
- **THEN** 按键解析为 `library.search`
