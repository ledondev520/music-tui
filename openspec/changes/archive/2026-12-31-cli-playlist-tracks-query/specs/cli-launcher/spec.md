## ADDED Requirements

### Requirement: 歌单曲目查询过滤

命令行 SHALL 允许 `--playlist-tracks <名称> --query <查询>` 与 `--playlist-tracks-json <名称> --query <查询>`：按与 `--search` 相同的查询语义过滤歌单曲目并保持歌单顺序，文本输出格式与 `<N> tracks` 摘要、JSON 数组形状与 `--playlist-tracks-json` 一致（N 为过滤后的条数，无匹配为 `0 tracks` / `[]`）。`--query` 现可配合 `--export-playlist`、`--playlist-tracks`、`--playlist-tracks-json`、`--playlist-add-search`、`--playlist-remove-search`；空白查询、未配对 `--query` 或与其他一次性模式混用 SHALL 以 2 退出。

#### Scenario: 过滤文本列表

- **WHEN** 歌单 Road 含 Alpha、Beta、Gamma 且用户运行 `music-tui --playlist-tracks Road --query "t:alp"`
- **THEN** 只输出 Alpha 行并以 `1 tracks` 结尾且退出 0

#### Scenario: 过滤 JSON 与无匹配

- **WHEN** 用户运行 `--playlist-tracks-json Road --query "zzz"`
- **THEN** 输出 `[]` 并退出 0

#### Scenario: 参数错误

- **WHEN** 用户运行 `--playlist-tracks Road --query " "` 或 `--query x --stats`
- **THEN** 以 2 退出并输出可读错误
