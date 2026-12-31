## ADDED Requirements

### Requirement: 队列去重键位

键位注册表 SHALL 在队列浮层作用域（overlay.queue）把 `queue.dedupe` 绑定到 `D`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。其他作用域 SHALL NOT 把 `D` 解析为 `queue.dedupe`。

#### Scenario: 队列浮层按 D

- **WHEN** 队列浮层打开且用户按 `D`
- **THEN** 解析为 `queue.dedupe` 并去除重复队列条目

#### Scenario: 其他作用域

- **WHEN** 本地曲库或歌单曲目层按 `D`
- **THEN** 不解析为 `queue.dedupe`
