## ADDED Requirements

### Requirement: 歌单列表整单切换收藏

在歌单列表层选中歌单触发 `library.like`（`L`）SHALL 对当前歌单全部曲库曲目执行整单收藏切换：若歌单中任一曲目已收藏，则移除其中全部已收藏曲目并显示 `Unfavorited N tracks` / `已取消收藏 N 首曲目`；否则把歌单全部曲目加入收藏并显示 `Favorited N tracks` / `已收藏 N 首曲目`。只统计成员变化数量，切换后歌单列表的曲目数与收藏心形标记 SHALL 刷新，且不改变歌单自身曲目顺序；空歌单按 `L` 无操作。歌单曲目层的 `L` SHALL 保持单曲收藏语义不变。

#### Scenario: 整单加入收藏

- **WHEN** 歌单 Road 含 2 首曲目且均未收藏，用户在歌单列表层选中 Road 按 `L`
- **THEN** 两首曲目加入收藏歌单并显示 `Favorited 2 tracks`

#### Scenario: 已有收藏时整单移除

- **WHEN** Road 含 2 首曲目且其中 1 首已收藏，用户在歌单列表层对 Road 按 `L`
- **THEN** 仅移除那 1 首已收藏曲目并显示 `Unfavorited 1 tracks`

#### Scenario: 空歌单无操作

- **WHEN** 选中的歌单没有曲目，用户按 `L`
- **THEN** 收藏集合保持不变且不报错
