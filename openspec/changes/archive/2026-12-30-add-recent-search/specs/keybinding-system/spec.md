## ADDED Requirements

### Requirement: 最近播放浮层搜索绑定

键位注册表 SHALL 在最近播放浮层作用域（overlay.recent）把 `library.search` 绑定到 `/`；当最近播放过滤可见时该作用域的 Esc SHALL 解析为 `library.clear_filter`，否则 Esc SHALL 解析为 `replay.close`。帮助浮层与 README 生成键位表 SHALL 列出该绑定。

#### Scenario: 最近播放浮层按斜杠搜索

- **WHEN** 用户在最近播放浮层按 `/`
- **THEN** 触发 `library.search` 并打开搜索输入

#### Scenario: 过滤可见时 Esc 清除

- **WHEN** 最近播放过滤生效且输入已关闭时用户按 `Esc`
- **THEN** 解析为 `library.clear_filter` 而非 `replay.close`

#### Scenario: 无过滤时 Esc 关闭

- **WHEN** 最近播放浮层打开且无过滤时用户按 `Esc`
- **THEN** 解析为 `replay.close`
