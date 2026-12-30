## ADDED Requirements

### Requirement: 睡眠定时键位

键位注册表 SHALL 在全局作用域把 `playback.sleep_timer` 绑定到 `t`、把 `playback.sleep_cancel` 绑定到 `T`；帮助浮层与 README 生成键位表 SHALL 列出这两个绑定。文本输入作用域中的 `t` / `T` SHALL 继续作为普通字符写入输入框而不触发睡眠定时动作。

#### Scenario: 全局按 t 设定与 T 取消

- **WHEN** 用户在曲目列表按 `t`，随后按 `T`
- **THEN** 分别解析为 `playback.sleep_timer` 与 `playback.sleep_cancel`
- **AND** 帮助浮层与 README 键位表列出这两个绑定

#### Scenario: 输入框透传

- **WHEN** 用户在搜索输入框输入字符 `t` 或 `T`
- **THEN** 字符写入输入框
- **AND** 睡眠定时状态不变
