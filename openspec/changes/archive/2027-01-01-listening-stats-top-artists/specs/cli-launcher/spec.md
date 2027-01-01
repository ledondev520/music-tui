## ADDED Requirements

### Requirement: 收听统计艺术家排行

`--listening-stats` 与 `--listening-stats-json` SHALL 在每日统计与最常播放曲目之外输出播放次数最多的前 5 位艺术家排行：艺术家名称取曲目的艺术家（为空时回退到专辑艺术家并清理控制字符），按小写名称不区分大小写合并；无艺术家与专辑艺术家的曲目 SHALL NOT 计入排行。排行按播放次数降序、艺术家名称升序排列；文本模式每行输出 `Top artist: <艺术家><TAB><次数>`，JSON 输出 `top_artists` 数组（每项 `artist` 与 `plays`，无记录时为 `[]`）。`--query` 过滤曲目时排行 SHALL 只统计匹配曲目的播放。

#### Scenario: 文本排行

- **WHEN** 播放日志中 Miles 的曲目播放 1 次、Bill 的曲目播放 1 次、Miles 另一首曲目再播放 1 次（无查询）
- **THEN** 文本输出含 `Top artist: Miles<TAB>2` 与 `Top artist: Bill<TAB>1`，Miles 在前

#### Scenario: 空日志与 JSON

- **WHEN** 播放日志为空时运行 `music-tui --listening-stats-json`
- **THEN** JSON 含 `"top_artists": []`
