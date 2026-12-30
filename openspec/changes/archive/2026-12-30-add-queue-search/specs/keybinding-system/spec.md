## ADDED Requirements

### Requirement: 队列浮层搜索绑定

键位注册表 SHALL 在队列浮层作用域（overlay.queue）把 `library.search` 绑定到 `/`；当队列过滤可见时该作用域的 Esc SHALL 解析为 `library.clear_filter`，否则 Esc SHALL 解析为 `queue.close`。帮助浮层与 README 生成键位表 SHALL 列出该绑定。

#### Scenario: 队列浮层按斜杠搜索

- **WHEN** 用户在队列浮层按 `/`
- **THEN** 触发 `library.search` 并打开搜索输入

#### Scenario: 队列过滤可见时 Esc 清除

- **WHEN** 队列过滤生效且输入已关闭时用户按 `Esc`
- **THEN** 解析为 `library.clear_filter` 而非 `queue.close`

#### Scenario: 队列无过滤时 Esc 关闭

- **WHEN** 队列浮层打开且无过滤时用户按 `Esc`
- **THEN** 解析为 `queue.close`
