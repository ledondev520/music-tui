## ADDED Requirements

### Requirement: 歌单列表整单播放

歌单列表层级触发 `playlist.play` SHALL 把光标选中歌单（含收藏歌单）的有效曲目作为当前播放列表并从歌单首项开始播放：播放器 `filteredIdxs` SHALL 替换为该歌单曲目顺序且随机序列失效；列表过滤生效时 SHALL 先清除过滤并作用于显示光标对应的真实歌单。歌单为空或没有有效曲目时 SHALL 保持当前播放不变并显示本地化错误提示。播放整单 SHALL NOT 退出歌单列表层级。

#### Scenario: 从歌单列表播放整单

- **WHEN** 用户在歌单列表层对包含曲目 A、B 的歌单触发 `playlist.play`
- **THEN** 当前播放列表变为 A、B 并开始播放 A
- **AND** 用户仍停留在歌单列表层级

#### Scenario: 过滤态播整单

- **WHEN** 歌单列表搜索过滤生效时用户触发 `playlist.play`
- **THEN** 列表过滤被清除并播放显示光标对应歌单的首项

#### Scenario: 空歌单不播放

- **WHEN** 光标选中空歌单时用户触发 `playlist.play`
- **THEN** 当前播放状态不变并显示本地化错误提示
