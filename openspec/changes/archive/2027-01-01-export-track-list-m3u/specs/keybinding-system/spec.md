## ADDED Requirements

### Requirement: 曲目列表导出 M3U 键位

键位注册表 SHALL 在本地曲库曲目列表作用域与歌单曲目列表作用域把 `library.export_m3u` 绑定到 `w`；分组视图、歌单列表与各浮层 SHALL NOT 把该键解析为 `library.export_m3u`（它们仍解析为各自的导出动作）。帮助浮层与 README 生成键位表 SHALL 列出该绑定。

#### Scenario: 曲目列表按 w 解析为导出

- **WHEN** 用户在本地曲库平铺曲目列表或歌单曲目列表按下 `w`
- **THEN** 解析为 `library.export_m3u`
- **AND** 该绑定出现在 README 普通模式与歌单曲目键位表中

#### Scenario: 分组视图与浮层不解析为曲目列表导出

- **WHEN** 用户在专辑分组视图、歌单列表或队列浮层按下 `w`
- **THEN** 不解析为 `library.export_m3u`
