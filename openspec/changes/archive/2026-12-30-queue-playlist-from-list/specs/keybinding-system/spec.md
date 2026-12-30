## ADDED Requirements

### Requirement: 歌单列表整单入队键位

键位注册表 SHALL 在歌单列表作用域把 `queue.playlist_append` 绑定到 `I`、把 `queue.playlist_play_next` 绑定到 `H`；本地曲库、歌单曲目层级及其余作用域 SHALL NOT 把 `I`/`H` 解析为这两个动作（曲目层仍解析为 `queue.append`/`queue.insert_next`）。README 生成键位表 SHALL 列出这两个绑定。

#### Scenario: 歌单列表按 I 入队

- **WHEN** 用户在歌单列表层按 `I`
- **THEN** 解析为 `queue.playlist_append`

#### Scenario: 歌单列表按 H 下一首播放整单

- **WHEN** 用户在歌单列表层按 `H`
- **THEN** 解析为 `queue.playlist_play_next`

#### Scenario: 曲目层键位不受影响

- **WHEN** 用户在本地曲库或歌单曲目层按 `e` 或 `E`
- **THEN** 解析为 `queue.append` 或 `queue.insert_next`
