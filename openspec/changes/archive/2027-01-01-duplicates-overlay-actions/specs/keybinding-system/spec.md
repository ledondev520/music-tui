## ADDED Requirements

### Requirement: 重复曲目报告浮层曲目操作键位

键位注册表 SHALL 在重复曲目报告浮层作用域把 `library.add_to_playlist` 绑定到 `a`、把 `library.track_info` 绑定到 `i`、把 `library.like` 绑定到 `L`、把 `nav.jump_playing` 绑定到 `c`。帮助浮层与 README 生成键位表 SHALL 列出这些键位。

#### Scenario: 浮层键解析

- **WHEN** 重复曲目报告浮层打开且用户按 `a`、`i`、`L` 或 `c`
- **THEN** 分别解析为 `library.add_to_playlist`、`library.track_info`、`library.like` 与 `nav.jump_playing`
