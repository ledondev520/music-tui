## ADDED Requirements

### Requirement: 分组视图随机播放键位

键位注册表 SHALL 在分组视图作用域把 `library.shuffle_play_group` 绑定到 `S`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。本地曲目层、歌单曲目层、歌单列表与队列浮层对 `S` 的解析 SHALL NOT 受影响。

#### Scenario: 分组视图按 S

- **WHEN** 用户在专辑或艺术家分组视图按 `S`
- **THEN** 解析为 `library.shuffle_play_group` 并随机顺序播放整组
- **AND** 帮助浮层与 README 键位表列出该绑定

#### Scenario: 其他作用域 S 语义不变

- **WHEN** 用户在本地曲目层或歌单列表按 `S`
- **THEN** 解析结果分别不是 `library.shuffle_play_group`
