## ADDED Requirements

### Requirement: 分组视图未知名称本地化

Albums 与 Artists 分组视图中，缺失专辑名或艺术家名的分组显示标题 SHALL 使用当前界面语言对应的本地化文案（`unknown_album` / `unknown_artist`），SHALL NOT 直接显示英文哨兵 `Unknown Artist`；切换界面语言后分组视图标题 SHALL 以新语言渲染。

#### Scenario: 中文界面未知艺术家分组

- **WHEN** 界面语言为中文且曲库包含缺少艺术家标签的曲目，用户在 Artists 分组视图查看
- **THEN** 该曲目所在分组标题显示为「未知艺术家」
- **AND** 不显示英文 `Unknown Artist`

#### Scenario: 英文界面未知专辑分组

- **WHEN** 界面语言为英文且曲库包含缺少专辑名的曲目，用户在 Albums 分组视图查看
- **THEN** 该分组标题显示为 `Unknown Album`
