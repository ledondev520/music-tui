## ADDED Requirements

### Requirement: 歌单去重键位

键位注册表 SHALL 在歌单曲目作用域（playlist.tracks）把 `playlist.dedupe` 绑定到 `D`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。其他作用域（含队列浮层、本地曲库、歌单列表）SHALL NOT 把 `D` 解析为 `playlist.dedupe`（队列浮层仍解析为 `queue.dedupe`）。

#### Scenario: 歌单曲目层按 D

- **WHEN** 歌单曲目层且用户按 `D`
- **THEN** 解析为 `playlist.dedupe` 并去除重复歌单曲目

#### Scenario: 队列浮层与本地曲库

- **WHEN** 队列浮层或本地曲库按 `D`
- **THEN** 不解析为 `playlist.dedupe`
