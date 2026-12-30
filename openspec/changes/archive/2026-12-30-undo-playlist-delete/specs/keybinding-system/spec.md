## ADDED Requirements

### Requirement: 歌单列表撤销删除键位

键位注册表 SHALL 在歌单列表作用域把 `playlist.undo_delete` 绑定到 `u`；歌单曲目层级 SHALL NOT 把 `u` 解析为 `playlist.undo_delete`（该层仍解析为 `playlist.undo`）。帮助浮层与 README 生成键位表 SHALL 列出该绑定。

#### Scenario: 歌单列表按 u 撤销删除

- **WHEN** 用户在歌单列表层按 `u`
- **THEN** 解析为 `playlist.undo_delete`

#### Scenario: 歌单曲目层按 u 仍为撤销移除

- **WHEN** 用户在歌单曲目层按 `u`
- **THEN** 解析为 `playlist.undo`
