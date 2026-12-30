## ADDED Requirements

### Requirement: 撤销删除歌单

歌单删除确认后 5 秒内，歌单列表层触发 `playlist.undo_delete` SHALL 恢复被删除的歌单：名称、原歌单 ID、手动顺序位置与全部曲目顺序 SHALL 恢复并持久化，光标 SHALL 定位到恢复的歌单，状态栏显示本地化恢复提示。超过 5 秒、没有撤销记录或该歌单 ID 已重新存在时 SHALL 不写库并显示本地化撤销已过期提示；删除收藏歌单已被禁止，不产生撤销记录。撤销记录只保留最近一次删除，新的删除覆盖旧记录。

#### Scenario: 删除后撤销恢复歌单

- **WHEN** 用户确认删除包含曲目 A、B 的歌单并在 5 秒内触发 `playlist.undo_delete`
- **THEN** 该歌单以原名称、原列表位置与曲目 A、B 的顺序重新出现
- **AND** 光标定位到恢复的歌单且状态栏显示恢复提示

#### Scenario: 超过 5 秒不恢复

- **WHEN** 删除歌单 5 秒后触发 `playlist.undo_delete`
- **THEN** 歌单不被恢复且状态栏提示撤销已过期

#### Scenario: 没有撤销记录

- **WHEN** 此前未删除歌单时触发 `playlist.undo_delete`
- **THEN** 歌单列表不变且状态栏提示撤销已过期

#### Scenario: 撤销记录被新的删除覆盖

- **WHEN** 用户删除歌单 1 后在 5 秒内又删除歌单 2 并触发 `playlist.undo_delete`
- **THEN** 只恢复歌单 2，歌单 1 保持删除状态
