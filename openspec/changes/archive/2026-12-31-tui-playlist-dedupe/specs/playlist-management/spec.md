## ADDED Requirements

### Requirement: 歌单曲目去重

歌单曲目层触发 `playlist.dedupe` SHALL 按与 CLI `--dedupe-playlist` 相同的规则移除重复歌曲（小写艺术家/专辑/标题身份，保留最高音质副本，音质相同时保留首次出现），并写回新的歌单顺序；触发时 SHALL 先清除歌单搜索过滤，光标定位到保留曲目，状态栏显示包含移除数量与歌单名的本地化瞬态提示（2 秒自动清除）。歌单为空、只有 1 首或没有重复时触发 SHALL 无操作且不显示提示。去重后 5 秒内触发 `playlist.undo` SHALL 恢复去重前的完整曲目顺序与光标；歌单随后被其他操作改变或超时 SHALL 不再恢复并提示撤销已过期。去重 SHALL NOT 影响当前播放、队列或其他歌单。

#### Scenario: 去除重复歌曲

- **WHEN** 歌单 Road 含同一歌曲的 MP3 与 FLAC 两个副本及其它曲目，用户在歌单曲目层触发 `playlist.dedupe`
- **THEN** 重复歌曲只保留最高音质副本，其余重复项被移除，歌单顺序写回且状态栏显示移除数量

#### Scenario: 无可去重项

- **WHEN** 歌单没有重复歌曲或只有 1 首曲目时触发 `playlist.dedupe`
- **THEN** 歌单不变且状态栏不显示提示

#### Scenario: 撤销去重

- **WHEN** 用户触发 `playlist.dedupe` 后 5 秒内触发 `playlist.undo`
- **THEN** 歌单恢复去重前的完整曲目顺序与光标
