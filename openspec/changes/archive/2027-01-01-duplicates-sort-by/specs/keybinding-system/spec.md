## ADDED Requirements

### Requirement: 重复曲目报告排序键位

键位注册表 SHALL 在重复曲目报告浮层作用域把 `duplicates.sort` 绑定到 `o`，其他作用域 SHALL NOT 把 `o` 解析为该动作；帮助浮层与 README 生成键位表 SHALL 列出该键位与本地化说明。

#### Scenario: 帮助与 README 列出排序键位

- **WHEN** 用户查看重复曲目报告键位表
- **THEN** 可见 `o` 对应当前重复报告排序
