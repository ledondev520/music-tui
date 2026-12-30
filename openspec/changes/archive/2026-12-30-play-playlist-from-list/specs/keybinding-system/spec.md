## ADDED Requirements

### Requirement: 歌单列表播放键位

键位注册表 SHALL 在歌单列表作用域把 `playlist.play` 绑定到 `P`；其他作用域 SHALL NOT 把 `P` 解析为 `playlist.play`（`Enter` 仍解析为 `playlist.open` 进入歌单层级）。README 生成键位表 SHALL 列出该绑定。

#### Scenario: 歌单列表按 P 播放整单

- **WHEN** 用户在歌单列表层按 `P`
- **THEN** 解析为 `playlist.play`

#### Scenario: 曲目层按 P 不触发整单播放

- **WHEN** 用户在本地曲库曲目层按 `P`
- **THEN** 不解析为 `playlist.play`
