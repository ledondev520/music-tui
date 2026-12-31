## ADDED Requirements

### Requirement: 队列移除缺失条目键位

键位注册表 SHALL 在队列浮层作用域（overlay.queue）把 `queue.prune` 绑定到 `X`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。其他作用域（含本地曲库、歌单列表、最近 / 最常播放浮层）SHALL NOT 把 `X` 解析为 `queue.prune`。

#### Scenario: 队列浮层清理键位

- **WHEN** 队列浮层打开时用户按 `X`
- **THEN** 解析为 `queue.prune` 并移除队列中不在曲库的条目
- **WHEN** 本地曲库或歌单列表层级用户按 `X`
- **THEN** 不解析为 `queue.prune`
