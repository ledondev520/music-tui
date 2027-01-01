## ADDED Requirements

### Requirement: 收听统计专辑排行

`--listening-stats` 与 `--listening-stats-json` SHALL 在最常播放艺术家排行之后输出播放次数最多的前 5 张专辑：专辑名取曲目专辑（清理控制字符），艺术家取与艺术家排行相同的标签；按专辑名与艺术家（均小写）合并，专辑名为空的曲目不计入。排行按播放次数降序、专辑名升序、艺术家升序；文本每行输出 `Top album: <专辑><TAB><艺术家><TAB><次数>`，JSON 增加 `top_albums` 数组（字段 `artist`、`album`、`plays`，无排行时为 `[]`）。

#### Scenario: 文本与 JSON 专辑排行

- **WHEN** 播放日志中 Miles 的专辑 Kind 曲目播放 2 次、Bill 的专辑 Portrait 曲目播放 1 次，用户运行 `music-tui --listening-stats`
- **THEN** 输出含 `Top album: Kind<TAB>Miles<TAB>2` 与 `Top album: Portrait<TAB>Bill<TAB>1`，Kind 在 Portrait 之前
- **WHEN** 播放日志为空时运行 `music-tui --listening-stats-json`
- **THEN** JSON 含 `"top_albums": []`

#### Scenario: 过滤后专辑排行

- **WHEN** 用户运行 `music-tui --listening-stats --query s:bill`
- **THEN** 专辑排行仅包含 Bill 的专辑
