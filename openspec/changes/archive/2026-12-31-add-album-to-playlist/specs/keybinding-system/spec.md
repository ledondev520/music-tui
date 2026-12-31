## ADDED Requirements

### Requirement: 分组视图整组加入歌单键位

键位注册表 SHALL 在分组视图作用域（group）把 `library.add_group_to_playlist` 绑定到 `a`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。本地曲库曲目层 SHALL NOT 把 `a` 解析为 `library.add_group_to_playlist`（仍解析为 `library.add_to_playlist`），歌单曲目层 SHALL NOT 解析为它（仍解析为 `playlist.add_track`）。

#### Scenario: 分组视图按 a 整组加入歌单

- **WHEN** 用户在专辑或艺术家分组视图按 `a`
- **THEN** 解析为 `library.add_group_to_playlist` 并打开带整组目标的添加浮层
- **AND** 帮助浮层与 README 键位表列出该绑定

#### Scenario: 曲目层 a 语义不变

- **WHEN** 用户在本地曲库曲目层或歌单曲目层按 `a`
- **THEN** 仍解析为 `library.add_to_playlist` 或 `playlist.add_track`
