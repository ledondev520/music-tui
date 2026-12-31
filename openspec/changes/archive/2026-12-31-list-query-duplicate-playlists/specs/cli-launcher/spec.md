## ADDED Requirements

### Requirement: 歌单与歌词偏移列表查询过滤

命令行 SHALL 允许 `--list-playlists`、`--list-playlists-json`、`--list-lyrics-offsets`、`--list-lyrics-offsets-json` 配合 `--query <查询>`：歌单列表按与歌单列表搜索相同的语义（空白分隔词项 AND、双引号短语、大小写不敏感子串）匹配歌单显示名（内置收藏显示为 `Favorites`）；歌词偏移列表按同样的大小写不敏感词项 AND 子串匹配条目路径或曲目 ID（孤立键仅匹配 ID）。过滤 SHALL 先于 `--sort-by` 与 `--limit`；文本模式的跳过孤立键与计数口径不变。空白查询或与不支持的模式同用 SHALL 以退出码 2 退出；模式保持只读。

#### Scenario: 过滤歌单列表

- **WHEN** 歌单含 Favorites、Road、Late Night，用户运行 `music-tui --list-playlists --query night`
- **THEN** 只输出 `Late Night` 一行，计数与排序按过滤后结果

#### Scenario: 过滤歌词偏移

- **WHEN** 偏移条目路径为 `/m/a.mp3` 与 `/m/b.mp3`，用户运行 `music-tui --list-lyrics-offsets-json --query "a.mp3"`
- **THEN** JSON 数组只含 `/m/a.mp3` 的条目

#### Scenario: 参数错误

- **WHEN** 用户运行 `--list-playlists --query " "` 或 `--list-lyrics-offsets --query " "`
- **THEN** 以退出码 2 退出并输出可读错误

## ADDED Requirements

### Requirement: 重复组报告过滤截断与 scrobble 限制

命令行 SHALL 允许 `--duplicate-report` 与 `--duplicate-report-json` 配合 `--query <查询>` 与 `--limit <N>`：保留组内任一成员曲目按 `--search` 搜索语义匹配查询的整组（组内成员、组排序与最佳格式规则不变），再按组数截断为前 N 组，文本末行 `<N> duplicate groups` 与 JSON 数组为过滤截断后的结果。命令行 SHALL 允许 `--scrobble-export` 与 `--scrobble-export-json` 配合 `--limit <N>`：在 `--query` 过滤后按从旧到新顺序只保留前 N 条，`<N> plays` 摘要与 JSON 数组随截断结果变化。非法字段或非正 `--limit`、空白查询或与不支持的模式同用 SHALL 以退出码 2 退出；模式保持只读。

#### Scenario: 过滤重复组

- **WHEN** 曲库含重复组（Artist X）与非重复组，用户运行 `music-tui --duplicate-report --query "s:X" --limit 1`
- **THEN** 只输出匹配查询的第一组，末行为 `1 duplicate groups`
- **WHEN** 用户运行 `--duplicate-report-json --query "s:X" --limit 0`
- **THEN** 以退出码 2 退出并输出可读错误

#### Scenario: 限制 scrobble 导出

- **WHEN** 播放历史含 3 条记录，用户运行 `music-tui --scrobble-export --limit 2`
- **THEN** 只输出最早的 2 条记录，末行为 `2 plays`
