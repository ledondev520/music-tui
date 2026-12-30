## ADDED Requirements

### Requirement: 歌单曲目层级搜索绑定

键位注册表 SHALL 在 `playlist.tracks` 作用域绑定 `library.search` 到 `/`，并在该作用域存在可见过滤时绑定 `library.clear_filter` 到 `Esc`；这些绑定 SHALL 由注册表派生到帮助浮层与 README 键位表。

#### Scenario: 歌单曲目按斜杠搜索

- **WHEN** 用户在歌单曲目层级按 `/`
- **THEN** 触发 `library.search` 并进入搜索输入态

#### Scenario: 歌单曲目清除过滤绑定

- **WHEN** 歌单曲目层级存在生效的搜索过滤时按 `Esc`
- **THEN** 触发 `library.clear_filter` 而非返回歌单列表
