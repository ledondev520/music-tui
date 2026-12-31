## ADDED Requirements

### Requirement: 浮层加入歌单键位

键位注册表 SHALL 在队列浮层（overlay.queue）、最近播放浮层（overlay.recent）与最常播放浮层（overlay.top_played）作用域把 `library.add_to_playlist` 绑定到 `a`，与本地曲库曲目层保持同一物理键；帮助浮层与 README 生成键位表 SHALL 列出这些绑定。分组视图的 `a` 仍解析为 `library.add_group_to_playlist`，本地曲库曲目层的 `a` 仍解析为 `library.add_to_playlist`，互不影响。浮层 footer 既有槽位不变。

#### Scenario: 队列浮层按 a 加入歌单

- **WHEN** 队列浮层打开且用户按 `a`
- **THEN** 解析为 `library.add_to_playlist` 并打开带选中队列条目目标的添加浮层
- **AND** 帮助浮层与 README 键位表列出该绑定

#### Scenario: 历史浮层按 a 加入歌单

- **WHEN** 最近播放或最常播放浮层打开且用户按 `a`
- **THEN** 解析为 `library.add_to_playlist` 并打开以当前选中行为目标的添加浮层

#### Scenario: 其他作用域语义不变

- **WHEN** 用户在分组视图或本地曲库曲目层按 `a`
- **THEN** 分别仍解析为 `library.add_group_to_playlist` 与 `library.add_to_playlist`
