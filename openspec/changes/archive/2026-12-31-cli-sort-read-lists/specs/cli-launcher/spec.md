## ADDED Requirements

### Requirement: 搜索结果与歌单曲目列表排序命令行

命令行 SHALL 允许 `--search <查询>`、`--search-json <查询>`、`--search <查询> --export-out <路径>` 与 `--playlist-tracks <名称>`、`--playlist-tracks-json <名称>` 配合 `--sort-by <字段>`（`artist_album`、`title`、`album`、`year`、`duration`、`format`、`added`）：先按各模式原有语义过滤（查询匹配 / `--query` 过滤歌单），再用共享曲库排序语义对结果排序，文本行与 `Matched N tracks` / `<N> tracks` 摘要、JSON 数组、导出的 M3U 均按排序后的顺序输出，`--limit` 截断发生在排序之后；未给 `--sort-by` 时保持曲库默认顺序 / 歌单原顺序。未知 `--sort-by` 字段或与不支持的模式（如 `--search-queue`、`--stats`）配对 SHALL 以 2 退出并输出可读错误，排序不得修改持久化数据。

#### Scenario: 搜索按标题排序

- **WHEN** 曲库含 X/Alpha、Y/Beta、Comp Artist/Gamma（默认顺序不同），用户运行 `music-tui --search "y:2000" --sort-by title` 能匹配多首曲目
- **THEN** 匹配结果按标题升序输出并以 `Matched N tracks` 结尾且退出 0

#### Scenario: 搜索 JSON 与导出排序

- **WHEN** 用户运行 `music-tui --search-json "s:X" --sort-by title` 或 `--search "y:2000" --sort-by title --export-out /tmp/s.m3u --limit 1`
- **THEN** JSON 数组按标题顺序排列；导出的 M3U 只含排序后的第一首曲目并打印 `Exported 1 tracks to /tmp/s.m3u`

#### Scenario: 歌单曲目过滤后排序

- **WHEN** 歌单 Road 含 Gamma、Beta、Alpha 且用户运行 `music-tui --playlist-tracks Road --sort-by title` 或 `--playlist-tracks-json Road --query "s:X" --sort-by duration`
- **THEN** 输出按指定字段排序后的曲目，摘要计数与 JSON 数组为排序后结果的条数，歌单原顺序不变

#### Scenario: 参数错误

- **WHEN** 用户运行 `--search x --sort-by nope`、`--search-queue x --sort-by title` 或 `--playlist-tracks Road --sort-by nope`
- **THEN** 以 2 退出并输出可读错误
