## MODIFIED Requirements

### Requirement: 仅收藏筛选键位

键位注册表 SHALL 在 `local.tracks`、`local.groups` 与 `group` 作用域把 `library.only_favorites` 绑定到 `F`，并在 `playlist.tracks` 作用域把 `library.only_favorites` 绑定到 `F`；帮助浮层与 README 生成键位表 SHALL 列出该绑定。歌单列表、各浮层与输入作用域 SHALL NOT 把 `F` 解析为 `library.only_favorites`。

#### Scenario: 本地曲库作用域解析

- **WHEN** 用户在本地曲目列表或分组视图按 `F`
- **THEN** 解析为 `library.only_favorites`
- **WHEN** 用户在歌单曲目列表按 `F`
- **THEN** 解析为 `library.only_favorites`
- **WHEN** 用户在歌单列表按 `F`
- **THEN** 解析结果不是 `library.only_favorites`
