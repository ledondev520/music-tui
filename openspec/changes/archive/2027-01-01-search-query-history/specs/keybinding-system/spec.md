## ADDED Requirements

### Requirement: 搜索历史键位

键位注册表 SHALL 在搜索输入作用域把 `library.search_history_prev` 绑定到 `Ctrl+P`、把 `library.search_history_next` 绑定到 `Ctrl+N`；帮助浮层与 README 生成键位表 SHALL 列出这两个绑定。其他作用域 SHALL NOT 把这些键解析为搜索历史动作。

#### Scenario: 搜索输入中解析

- **WHEN** 搜索输入框打开且用户按 `Ctrl+P` 或 `Ctrl+N`
- **THEN** 分别解析为 `library.search_history_prev` 与 `library.search_history_next`
- **WHEN** 用户在普通曲目列表按 `Ctrl+P`
- **THEN** 解析结果不是 `library.search_history_prev`
