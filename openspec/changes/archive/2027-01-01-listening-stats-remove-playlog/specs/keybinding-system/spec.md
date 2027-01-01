## ADDED Requirements

### Requirement: 收听统计浮层按曲目移除键位

键位注册表 SHALL 在收听统计浮层作用域把 `listening_stats.remove_playlog` 绑定到 `x`；搜索输入作用域 SHALL NOT 把 `x` 解析为该动作。帮助浮层与 README 生成键位表 SHALL 列出该绑定。

#### Scenario: 浮层键解析

- **WHEN** 收听统计浮层打开且用户按 `x`
- **THEN** 按键解析为 `listening_stats.remove_playlog`
- **WHEN** 搜索输入框打开且用户按 `x`
- **THEN** 解析结果不是 `listening_stats.remove_playlog`，字符作为查询输入
