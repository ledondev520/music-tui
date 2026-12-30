## MODIFIED Requirements

### Requirement: 歌单列表顺序稳定

歌单列表 SHALL 默认按创建时间升序排列，内置收藏歌单 SHALL 固定在首位；创建时间相同（同一秒内创建或多个历史记录时间戳相等）时 SHALL 按插入顺序稳定排列，多次加载结果一致。歌单列表层触发 `playlist.list_move_down` / `playlist.list_move_up` SHALL 将选中歌单在收藏之外的列表中下移 / 上移一位并立即持久化，光标 SHALL 跟随被移动的歌单；首项上移与末项下移 SHALL 无效果；内置收藏歌单 SHALL NOT 被移动。列表过滤生效时移动 SHALL 作用于光标对应的真实歌单，且光标保持在过滤结果内的该歌单上。新建歌单 SHALL 追加到列表末尾。

#### Scenario: 同秒创建顺序稳定

- **WHEN** 用户在同一秒内依次创建歌单 A、B、C，并多次加载歌单列表
- **THEN** 每次返回顺序均为 A、B、C
- **AND** 收藏歌单仍在列表首位

#### Scenario: 跨重启顺序不变

- **WHEN** 多个歌单的创建时间相同，用户重启应用后重新加载歌单列表
- **THEN** 歌单列表顺序与重启前一致

#### Scenario: 下移与上移

- **WHEN** 用户在歌单列表层选中第二个歌单触发 `playlist.list_move_down`，随后选中它触发 `playlist.list_move_up`
- **THEN** 歌单先后移到第三位再回到原位
- **AND** 重启应用后顺序保持

#### Scenario: 边界与收藏

- **WHEN** 用户选中收藏歌单或首位歌单触发 `playlist.list_move_up`，或选中末位歌单触发 `playlist.list_move_down`
- **THEN** 歌单列表顺序不变且不报错
- **AND** 收藏歌单始终位于首位

#### Scenario: 过滤态移动真实歌单

- **WHEN** 歌单列表过滤生效且光标指向某匹配歌单，用户触发 `playlist.list_move_down`
- **THEN** 被移动的是该歌单在完整列表中的真实位置
- **AND** 光标仍停留在该歌单
