## ADDED Requirements

### Requirement: 歌单列表移动键位

键位注册表 SHALL 在歌单列表层作用域（playlist.list）把 `playlist.list_move_down` 绑定到 `J`、把 `playlist.list_move_up` 绑定到 `K`；帮助浮层与 README 生成键位表 SHALL 列出这两个绑定。曲目列表与队列浮层的既有 `J` / `K` 移动绑定 SHALL 保持各自语义不变。

#### Scenario: 歌单列表按 J/K 移动

- **WHEN** 用户在歌单列表层分别按 `J` 与 `K`
- **THEN** 分别解析为 `playlist.list_move_down` 与 `playlist.list_move_up`
- **AND** 帮助浮层与 README 键位表列出这两个绑定

#### Scenario: 曲目层移动语义不变

- **WHEN** 用户在歌单曲目层级或队列浮层按 `J`
- **THEN** 仍解析为原有的曲目移动动作
