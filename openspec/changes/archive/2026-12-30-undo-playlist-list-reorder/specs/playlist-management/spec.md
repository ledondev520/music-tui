## MODIFIED Requirements

### Requirement: 撤销删除歌单

歌单删除确认后 5 秒内，歌单列表层触发 `playlist.undo_delete` SHALL 恢复被删除的歌单：名称、原歌单 ID、手动顺序位置与全部曲目顺序 SHALL 恢复并持久化，光标 SHALL 定位到恢复的歌单，状态栏显示本地化恢复提示。超过 5 秒、没有撤销记录或该歌单 ID 已重新存在时 SHALL 不写库并显示本地化撤销已过期提示；删除收藏歌单已被禁止，不产生撤销记录。撤销记录与歌单列表移动共用同一 5 秒槽位：只保留最近一次删除或移动，新的操作覆盖旧记录。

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

## ADDED Requirements

### Requirement: 撤销歌单列表移动

歌单列表层触发 `playlist.list_move_down` / `playlist.list_move_up` 后 5 秒内，触发 `playlist.undo_delete` SHALL 将收藏之外歌单的顺序恢复为移动前的完整顺序并持久化，光标 SHALL 定位到被移动的歌单，状态栏显示本地化顺序恢复提示。超过 5 秒、没有撤销记录或歌单列表顺序在移动后已被改变（再次移动、删除、新建、导入、复制）时 SHALL 不修改任何歌单并显示本地化撤销已过期提示。撤销记录只保留最近一次移动或删除，新的操作覆盖旧记录。

#### Scenario: 撤销移动恢复顺序

- **WHEN** 歌单列表为 Favorites、A、B、C，用户选中 B 触发 `playlist.list_move_down` 后 5 秒内触发 `playlist.undo_delete`
- **THEN** 歌单顺序恢复为 Favorites、A、B、C 并持久化
- **AND** 光标定位到 B 且状态栏显示顺序恢复提示

#### Scenario: 连续移动只撤销最近一次

- **WHEN** 用户连续两次触发 `playlist.list_move_down` 后在 5 秒内触发 `playlist.undo_delete`
- **THEN** 歌单顺序恢复到第二次移动之前的状态

#### Scenario: 移动后列表变更则撤销过期

- **WHEN** 用户移动歌单后新建或删除了另一个歌单，再触发 `playlist.undo_delete`
- **THEN** 歌单顺序保持不变且状态栏提示撤销已过期

#### Scenario: 移动撤销超时与无记录

- **WHEN** 移动歌单 5 秒后或在从未移动或删除歌单时触发 `playlist.undo_delete`
- **THEN** 歌单列表不变且状态栏提示撤销已过期
