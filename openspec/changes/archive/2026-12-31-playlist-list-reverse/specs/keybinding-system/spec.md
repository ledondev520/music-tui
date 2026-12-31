## ADDED Requirements

### Requirement: 歌单列表反转键位

键位注册表 SHALL 在歌单列表层作用域（playlist.list）把 `playlist.list_reverse` 绑定到 `V`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。其他作用域（含本地曲库、队列与最近 / 最常播放浮层）SHALL NOT 把 `V` 解析为 `playlist.list_reverse`（队列浮层与歌单曲目层的 `V` 仍解析为各自的反转动作）。

#### Scenario: 歌单列表按 V 反转

- **WHEN** 歌单列表层用户按 `V`
- **THEN** 解析为 `playlist.list_reverse`
- **AND** README 键位表列出该绑定

#### Scenario: 其他作用域不受影响

- **WHEN** 用户在队列浮层或歌单曲目层按 `V`
- **THEN** 分别解析为 `queue.reverse` 与 `playlist.reverse`
