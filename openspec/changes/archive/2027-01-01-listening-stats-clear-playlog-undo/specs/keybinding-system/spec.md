## ADDED Requirements

### Requirement: 收听统计浮层清空与撤销键位

键位注册表 SHALL 在收听统计浮层作用域把 `listening_stats.clear_playlog` 绑定到 `C`、把 `listening_stats.undo_clear` 绑定到 `u`；搜索输入作用域 SHALL NOT 把这两个键解析为对应动作。帮助浮层与 README 生成键位表 SHALL 列出这两个绑定。

#### Scenario: 浮层键解析

- **WHEN** 收听统计浮层打开且用户按 `C` 或 `u`
- **THEN** 分别解析为 `listening_stats.clear_playlog` 与 `listening_stats.undo_clear`
- **WHEN** 搜索输入框打开且用户按 `C`
- **THEN** 解析结果不是 `listening_stats.clear_playlog`，字符作为查询输入
