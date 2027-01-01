## ADDED Requirements

### Requirement: 添加到歌单浮层搜索键位

键位注册表 SHALL 在 「添加到歌单」浮层 作用域把 `library.search` 绑定到 `/`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。输入态 SHALL 复用 `library.search_play`、`library.search_cancel` 与导航键位；其他作用域的 `/` 解析 SHALL NOT 受影响。

#### Scenario: 浮层按斜杠打开搜索

- **WHEN** 用户在「添加到歌单」浮层按 `/`
- **THEN** 解析为 `library.search` 并聚焦共享搜索输入框

#### Scenario: 其他浮层作用域保持原绑定

- **WHEN** 用户在队列浮层按 `/`
- **THEN** 仍解析为 `library.search`，不进入「添加到歌单」浮层搜索态
