## MODIFIED Requirements

### Requirement: 设置列表过滤排序与截断

命令行 SHALL 允许 `--list-settings` 与 `--list-settings-json` 配合 `--query <查询>`、`--sort-by <字段>` 与 `--limit <N>`：`--query` SHALL 使用与曲目搜索相同的分词规则（空白分隔词项 AND、双引号保留短语、字段前缀解析为词干），每个词项 SHALL 大小写不敏感地同时匹配设置键或值（全部词项都命中才保留）；`--sort-by` 取 `key`（默认，键升序）或 `value`（值升序，值相同按键升序）；`--limit <N>` 只保留前 N 项；文本行与 JSON 对象均为处理后的结果，未提供时行为不变。非法字段、非正 `--limit`、空白查询或与其他不支持的模式同用 SHALL 以退出码 2 退出。

#### Scenario: 过滤排序并截断设置

- **WHEN** 设置含 `volume=0.8`、`language=zh`、`lyrics_online=1`，用户运行 `music-tui --list-settings --query lyric --limit 1`
- **THEN** 只输出 `lyrics_online<TAB>1`
- **WHEN** 用户运行 `--list-settings --sort-by value --limit 2`
- **THEN** 按键值升序输出前 2 项

#### Scenario: 设置值短语与字段前缀

- **WHEN** 设置值为 `Night Drive` 且用户运行 `music-tui --list-settings --query '"night drive"'` 或 `--query t:drive`
- **THEN** 输出该设置行

#### Scenario: 参数错误

- **WHEN** 用户运行 `--list-settings --sort-by tracks` 或 `--list-settings --limit -1`
- **THEN** 以退出码 2 退出并输出可读错误

### Requirement: 歌单与歌词偏移列表查询过滤

命令行 SHALL 允许 `--list-playlists`、`--list-playlists-json`、`--list-lyrics-offsets`、`--list-lyrics-offsets-json` 配合 `--query <查询>`：`--query` SHALL 使用与曲目搜索相同的分词规则（空白分隔词项 AND、双引号保留短语、字段前缀解析为词干），歌单列表每个词项大小写不敏感地匹配歌单显示名（内置收藏显示为 `Favorites`）；歌词偏移列表每个词项大小写不敏感地匹配条目路径或曲目 ID 任一（孤立键仅匹配 ID）。过滤 SHALL 先于 `--sort-by` 与 `--limit`；文本模式的跳过孤立键与计数口径不变。空白查询或与不支持的模式同用 SHALL 以退出码 2 退出；模式保持只读。

#### Scenario: 过滤歌单列表

- **WHEN** 歌单含 Favorites、Road、Late Night，用户运行 `music-tui --list-playlists --query night`
- **THEN** 只输出 `Late Night` 一行，计数与排序按过滤后结果

#### Scenario: 过滤歌词偏移

- **WHEN** 偏移条目路径为 `/m/a.mp3` 与 `/m/b.mp3`，用户运行 `music-tui --list-lyrics-offsets-json --query "a.mp3"`
- **THEN** JSON 数组只含 `/m/a.mp3` 的条目

#### Scenario: 歌词偏移按 ID 或短语匹配

- **WHEN** 偏移条目的曲目 ID 含 `track-9` 且用户运行 `music-tui --list-lyrics-offsets --query s:track-9`
- **THEN** 输出该偏移条目

#### Scenario: 参数错误

- **WHEN** 用户运行 `--list-playlists --query " "` 或 `--list-lyrics-offsets --query " "`
- **THEN** 以退出码 2 退出并输出可读错误
