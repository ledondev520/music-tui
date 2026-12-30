## ADDED Requirements

### Requirement: 歌单过滤导出键位

键位注册表 SHALL 在歌单列表作用域把 `playlist.export_filtered` 绑定到 `W`；其他作用域 SHALL NOT 把 `W` 解析为 `playlist.export_filtered`。README 生成键位表 SHALL 列出该绑定。

#### Scenario: 歌单列表按 W 导出

- **WHEN** 用户在歌单列表层按 `W`
- **THEN** 解析为 `playlist.export_filtered`

#### Scenario: 曲目层按 W 不触发导出

- **WHEN** 用户在本地曲库曲目层按 `W`
- **THEN** 不解析为 `playlist.export_filtered`
