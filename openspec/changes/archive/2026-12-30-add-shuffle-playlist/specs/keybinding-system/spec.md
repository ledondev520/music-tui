## ADDED Requirements

### Requirement: 歌单随机重排键位

键位注册表 SHALL 在歌单曲目层作用域（playlist.tracks）把 `playlist.shuffle` 绑定到 `S`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。本地曲目列表与其他作用域 SHALL NOT 解析 `S` 为歌单重排。

#### Scenario: 歌单曲目层按 S 重排

- **WHEN** 用户在歌单曲目层按 `S`
- **THEN** 解析为 `playlist.shuffle`
- **AND** 帮助浮层与 README 键位表列出该绑定

#### Scenario: 本地曲目列表不触发重排

- **WHEN** 用户在本地曲目列表按 `S`
- **THEN** 不解析为 `playlist.shuffle`
