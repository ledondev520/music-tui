## ADDED Requirements

### Requirement: 队列浮层收藏键位

键位注册表 SHALL 在队列浮层作用域（overlay.queue）把 `library.like` 绑定到 `L`，与曲目列表、最近播放与最常播放浮层保持同一物理键；触发时解析为 `library.like` 并作用于队列浮层光标选中条目（缺失条目无操作）。帮助浮层与 README 生成键位表 SHALL 在队列浮层分组列出该绑定；队列 footer 既有槽位不变。

#### Scenario: 队列浮层按 L 收藏

- **WHEN** 队列浮层打开且用户按 `L`
- **THEN** 解析为 `library.like` 并切换选中队列条目的收藏状态

#### Scenario: 帮助与键位表列出绑定

- **WHEN** 打开帮助浮层或查看 README 生成的队列浮层键位表
- **THEN** 列出 `L` 对应 `library.like`

#### Scenario: footer 槽位不变

- **WHEN** 队列浮层打开
- **THEN** footer 槽位保持既有顺序，不新增收藏 chip
