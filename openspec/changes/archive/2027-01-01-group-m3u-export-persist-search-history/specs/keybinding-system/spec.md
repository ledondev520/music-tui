## ADDED Requirements

### Requirement: 分组视图导出 M3U 键位

键位注册表 SHALL 在分组视图作用域把 `library.export_group_m3u` 绑定到 `w`、把 `library.export_all_groups_m3u` 绑定到 `W`；本地曲库曲目列表、歌单作用域与其他浮层 SHALL NOT 把这两个键解析为上述动作（歌单列表的 `w` / `W` 仍为其自身的歌单导出动作）。帮助浮层与 README 生成键位表 SHALL 列出这两个绑定。

#### Scenario: 分组视图按 w 与 W 解析为分组导出

- **WHEN** 用户在专辑视图或艺术家视图分别按下 `w` 与 `W`
- **THEN** `w` 解析为 `library.export_group_m3u`，`W` 解析为 `library.export_all_groups_m3u`
- **AND** 两个动作出现在 README 分组视图键位表中

#### Scenario: 曲目视图不解析分组导出

- **WHEN** 用户在本地曲库平铺曲目列表按下 `w` 或 `W`
- **THEN** 不解析为 `library.export_group_m3u` 或 `library.export_all_groups_m3u`
