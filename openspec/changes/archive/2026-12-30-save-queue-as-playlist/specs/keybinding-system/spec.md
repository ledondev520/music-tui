## ADDED Requirements

### Requirement: 队列浮层保存键位

键位注册表 SHALL 在队列浮层作用域（overlay.queue）把 `queue.save_playlist` 绑定到 `s`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。其他作用域 SHALL NOT 解析 `s` 为队列保存。

#### Scenario: 队列浮层按 s 保存

- **WHEN** 用户在队列浮层按 `s`
- **THEN** 解析为 `queue.save_playlist`
- **AND** 帮助浮层与 README 键位表列出该绑定
