## ADDED Requirements

### Requirement: 队列随机重排键位

键位注册表 SHALL 在队列浮层作用域（overlay.queue）把 `queue.shuffle` 绑定到 `S`；歌单曲目层级与本地曲库 SHALL NOT 把 `S` 解析为 `queue.shuffle`（歌单曲目层仍解析为 `playlist.shuffle`）。README 生成键位表与帮助浮层 SHALL 列出该绑定。

#### Scenario: 队列浮层按 S 重排

- **WHEN** 用户在队列浮层按 `S`
- **THEN** 解析为 `queue.shuffle`

#### Scenario: 歌单曲目层键位不受影响

- **WHEN** 用户在歌单曲目层按 `S`
- **THEN** 解析为 `playlist.shuffle`
