## ADDED Requirements

### Requirement: 最近播放键位绑定

键位注册表 SHALL 把 `replay.open` 绑定到 `5`（任意主视图可用），把 `replay.close` 绑定到 `Esc` 与 `replay.play_selected` 绑定到 `Enter`（最近播放浮层作用域下），并将浮层作用域纳入导航动作与 `nav.page_down` / `nav.page_up` 的解析范围。

#### Scenario: 按 5 打开最近播放

- **WHEN** 用户在任意主视图按 `5`
- **THEN** 触发 `replay.open` 打开最近播放浮层

#### Scenario: 浮层内按键解析

- **WHEN** 最近播放浮层打开时用户按 `Enter` 或 `Esc`
- **THEN** 分别解析为 `replay.play_selected` 与 `replay.close`
- **AND** `j` / `k` / `g` / `G` / `PgDn` / `PgUp` 按浮层光标移动解析
