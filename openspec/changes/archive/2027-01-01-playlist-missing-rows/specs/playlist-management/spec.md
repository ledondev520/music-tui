## ADDED Requirements

### Requirement: 歌单列表缺失行提示与清理

歌单列表每行在曲目数与总时长之后 SHALL 追加本地化缺失提示后缀（英文 ` · N missing`，中文 ` · N 缺失`，N 为 `playlist_tracks` 中已不在曲库的行数；N 为 0 时不显示）。在歌单列表层触发 `playlist.remove_missing`（`X`）SHALL 删除当前歌单的全部缺失行、保持有效曲目原有顺序，并刷新列表；删除数量大于 0 时显示 `Removed N missing tracks from <名称>` / `已从 <名称> 移除 N 条缺失曲目`，为 0 时显示 `No missing tracks` / `没有缺失曲目`。

#### Scenario: 显示缺失数量

- **WHEN** 歌单 Road 含 2 首有效曲目和 1 条已不在曲库的缺失行
- **THEN** 歌单列表 Road 行的曲目数与时长之后显示 ` · 1 missing`

#### Scenario: 清理缺失行

- **WHEN** 用户在歌单列表层选中 Road 按 `X`
- **THEN** 缺失行被删除，有效曲目顺序不变，状态栏显示 `Removed 1 missing tracks from Road`

#### Scenario: 没有缺失行

- **WHEN** 歌单没有缺失行，用户在歌单列表层按 `X`
- **THEN** 歌单内容不变，状态栏显示 `No missing tracks`
