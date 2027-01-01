## ADDED Requirements

### Requirement: 最近播放时间窗口切换键位

键位注册表 SHALL 在最近播放浮层作用域把 `replay.cycle_window` 绑定到 `d`；搜索输入作用域 SHALL NOT 把 `d` 解析为该动作。帮助浮层与 README 生成键位表 SHALL 列出该绑定。

#### Scenario: 浮层键解析

- **WHEN** 最近播放浮层打开且用户按 `d`
- **THEN** 按键解析为 `replay.cycle_window`
- **WHEN** 搜索输入框打开且用户按 `d`
- **THEN** 解析结果不是 `replay.cycle_window`，字符作为查询输入
