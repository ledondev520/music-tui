## ADDED Requirements

### Requirement: 清空歌单曲目与撤销

歌单曲目层级 SHALL 提供动作 `playlist.clear_tracks` 绑定按键 `C`：触发时清空当前歌单的全部曲目（歌单本身保留），刷新曲目列表与计数，状态栏显示 `Cleared <N> tracks from <歌单名>`（中文为 `已清空 <歌单名> 的 <N> 首曲目`），并记录 5 秒撤销快照；空歌单或没有打开的曲目时 `C` SHALL NOT 产生提示或快照。在快照未过期且当前歌单仍为空时按 `u`（`playlist.undo`）SHALL 按原顺序恢复全部曲目并在状态栏提示恢复成功；快照过期或歌单已被修改时撤销 SHALL 提示 `undo_expired` 且不改动歌单。撤销恢复 SHALL 只保留仍在曲库中的曲目并写回持久化歌单。

#### Scenario: 清空歌单后撤销

- **WHEN** 用户打开含 A、B、C 三首曲目的歌单并在曲目层级按 `C`
- **THEN** 歌单曲目列表变空且计数为 0，状态栏显示 `Cleared 3 tracks from <歌单名>`
- **AND** 5 秒内按 `u` 后歌单恢复为 A、B、C 且顺序不变

#### Scenario: 撤销过期或歌单已变更

- **WHEN** 清空后超过 5 秒再按 `u`，或清空后向歌单添加了其他曲目再按 `u`
- **THEN** 状态栏提示撤销已过期且歌单保持当前内容

#### Scenario: 空歌单按 C

- **WHEN** 用户打开空歌单并在曲目层级按 `C`
- **THEN** 不显示清空提示也不记录撤销快照
