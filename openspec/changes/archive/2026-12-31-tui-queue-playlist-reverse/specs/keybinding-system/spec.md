## ADDED Requirements

### Requirement: 队列与歌单反转键位

键位注册表 SHALL 在队列浮层作用域（overlay.queue）把 `queue.reverse` 绑定到 `V`，并在歌单曲目作用域（playlist.tracks）把 `playlist.reverse` 绑定到 `V`；帮助浮层与 README 生成键位表 SHALL 列出这两个绑定。其他作用域（含本地曲库、歌单列表、最近 / 最常播放浮层）SHALL NOT 把 `V` 解析为这两个动作。

#### Scenario: 队列浮层反转键位

- **WHEN** 队列浮层打开时用户按 `V`
- **THEN** 解析为 `queue.reverse` 并反转队列顺序

#### Scenario: 歌单曲目反转键位

- **WHEN** 歌单曲目层级用户按 `V`
- **THEN** 解析为 `playlist.reverse` 并反转歌单曲目顺序
- **WHEN** 本地曲库或歌单列表层级用户按 `V`
- **THEN** 不解析为 `queue.reverse` 或 `playlist.reverse`
