## ADDED Requirements

### Requirement: 歌单曲目反转

歌单曲目层级（playlist.tracks）的 `playlist.reverse`（`V`）SHALL 把当前歌单的曲目顺序反转并写回持久化歌单，清空活跃的曲目筛选、光标回到首项并显示本地化状态提示（含曲目数）；不超过 1 首曲目时 SHALL 为静默 no-op。反转 SHALL 支持 5 秒内通过 `playlist.undo`（`u`）恢复反转前顺序与光标；撤销窗口过期或歌单顺序在反转后被修改时 SHALL 提示过期且不修改歌单。

#### Scenario: 反转歌单曲目

- **WHEN** 歌单 Road 含 [a, b, c]，用户在歌单曲目层级按 `V`
- **THEN** 歌单顺序变为 [c, b, a] 并持久化，状态提示 `Reversed 3 tracks`（中文 `已反转 3 首曲目`）

#### Scenario: 撤销反转

- **WHEN** 反转后 5 秒内用户按 `u`
- **THEN** 歌单顺序恢复为 [a, b, c] 并写回持久化歌单
