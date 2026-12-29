## ADDED Requirements

### Requirement: 恢复歌单层级以歌曲 ID 为准

恢复会话中保存的歌单曲目层级时，SHALL 在已加载的歌单列表中按保存的歌单 ID 定位歌曲并将列表光标同步到该歌曲；歌曲已不存在时 SHALL 回到歌单列表层并把光标限制在有效范围内，不得出现光标所在歌曲与已加载曲目不匹配。

#### Scenario: 光标与保存 ID 不一致

- **WHEN** 保存的 `playlist_id` 指向列表中下标为 2 的歌单，但 `playlist_cursor` 为 0
- **THEN** 恢复后 `listCursor` 为 2
- **AND** 加载的曲目与界面显示的歌曲名称一致

#### Scenario: 保存的歌单已删除

- **WHEN** 保存的 `playlist_id` 不再存在于歌单列表
- **THEN** 恢复后层级为歌单列表
- **AND** 光标位于有效范围且不加载任何歌单曲目
