## ADDED Requirements

### Requirement: 歌单随机重排

歌单曲目层级触发 `playlist.shuffle` SHALL 将当前歌单曲目顺序随机打乱并立即持久化：重排后的歌单 SHALL 包含与重排前完全相同的曲目集合，所有曲目位置编号 SHALL 保持连续；歌单曲目不超过 1 首或歌单不存在时触发 SHALL 无效果且不报错。重排前存在搜索过滤时 SHALL 先清除过滤再重排，光标 SHALL 复位到首项；完成后状态栏 SHALL 显示包含曲目数的本地化瞬态提示（2 秒自动清除）。重排 SHALL NOT 影响正在播放的曲目、播放队列或其他歌单。

#### Scenario: 随机重排歌单

- **WHEN** 歌单包含 5 首曲目，用户在歌单曲目层级触发 `playlist.shuffle`
- **THEN** 歌单仍包含相同的 5 首曲目且位置编号连续
- **AND** 状态栏显示随机重排提示
- **AND** 重启应用后顺序保持

#### Scenario: 过滤态重排清除过滤

- **WHEN** 歌单曲目层搜索过滤生效时用户触发 `playlist.shuffle`
- **THEN** 搜索过滤被清除并显示完整歌单的随机顺序
- **AND** 光标位于首项

#### Scenario: 空歌单或单曲无操作

- **WHEN** 歌单为空或只有 1 首曲目时用户触发 `playlist.shuffle`
- **THEN** 歌单顺序不变且不报错
