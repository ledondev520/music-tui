## ADDED Requirements

### Requirement: 收听统计曲风排行

`--listening-stats` 与 `--listening-stats-json` SHALL 在最常播放专辑排行之后输出播放次数最多的前 5 个曲风：曲风名取曲目曲风标签（清理控制字符并去首尾空白），按曲风名（小写）合并，曲风为空的曲目不计入；排序为播放次数降序、曲风名（小写）升序、原写法升序。文本每行输出 `Top genre: <曲风><TAB><次数>`，JSON 增加 `top_genres` 数组（字段 `genre`、`plays`，无排行时为 `[]`）。

#### Scenario: 文本与 JSON 曲风排行

- **WHEN** 播放日志中 Miles 的曲目（曲风 Jazz）播放 2 次、Bill 的曲目（曲风 `jazz`）播放 1 次，用户运行 `music-tui --listening-stats`
- **THEN** 在 `Top album:` 行之后输出 `Top genre: Jazz<TAB>3`，且没有第二个 jazz 行
- **WHEN** 播放日志为空时运行 `music-tui --listening-stats-json`
- **THEN** JSON 含 `"top_genres": []`

#### Scenario: 过滤后曲风排行

- **WHEN** 用户运行 `music-tui --listening-stats --query s:bill`
- **THEN** 曲风排行仅包含 Bill 曲目的曲风并按其过滤后次数计数
