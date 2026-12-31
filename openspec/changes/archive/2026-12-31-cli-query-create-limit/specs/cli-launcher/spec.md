## ADDED Requirements

### Requirement: 新建歌单按查询预置曲目命令行

`--create-playlist <名称>` SHALL 支持修饰旗标 `--query <查询>`：按与 `--search` 相同的查询语义从曲库匹配曲目并保持曲库默认顺序，以唯一命名规则创建歌单（重名追加 ` (2)` 等后缀；`favorites` 拒绝并以 1 退出）后按匹配顺序写入全部匹配曲目（每首一次），打印 `Created playlist <实际歌单名> (<N> tracks)` 并退出 0；无匹配时创建空歌单并打印 `Created playlist <实际歌单名> (0 tracks)`。配合 `--dry-run` 时只打印 `Would create playlist <实际歌单名> (<N> tracks)` 并退出 0 且不改动数据库。同时提供 `--track` 与 `--query`、查询为空白或参数与其他一次性模式冲突时 SHALL 以 2 退出。

#### Scenario: 按查询预置曲目

- **WHEN** 曲库含 Alpha、Beta、Gamma，用户运行 `music-tui --create-playlist Road --query "t:alp"`
- **THEN** 创建歌单 Road 且仅含 Alpha，打印 `Created playlist Road (1 tracks)` 并退出 0

#### Scenario: 试运行与重名

- **WHEN** 已存在歌单 Road 且用户运行 `music-tui --create-playlist Road --query "s:X" --dry-run`
- **THEN** 打印 `Would create playlist Road (2) (<N> tracks)` 并退出 0，数据库中的歌单不变

#### Scenario: 参数错误

- **WHEN** 用户运行 `--create-playlist Road --track /m/a.mp3 --query "s:X"` 或 `--create-playlist Road --query " "`
- **THEN** 以 2 退出并输出可读错误

## MODIFIED Requirements

### Requirement: 歌单曲目查询过滤

命令行 SHALL 允许 `--playlist-tracks <名称> --query <查询>` 与 `--playlist-tracks-json <名称> --query <查询>`：按与 `--search` 相同的查询语义过滤歌单曲目并保持歌单顺序，文本输出格式与 `<N> tracks` 摘要、JSON 数组形状与 `--playlist-tracks-json` 一致（N 为过滤后的条数，无匹配为 `0 tracks` / `[]`）。`--query` 现可配合 `--export-playlist`、`--playlist-tracks`、`--playlist-tracks-json`、`--playlist-add-search`、`--playlist-remove-search` 与 `--create-playlist`；空白查询、未配对 `--query` 或与其他一次性模式混用 SHALL 以 2 退出。

#### Scenario: 过滤文本列表

- **WHEN** 歌单 Road 含 Alpha、Beta、Gamma 且用户运行 `music-tui --playlist-tracks Road --query "t:alp"`
- **THEN** 只输出 Alpha 行并以 `1 tracks` 结尾且退出 0

#### Scenario: 过滤 JSON 与无匹配

- **WHEN** 用户运行 `--playlist-tracks-json Road --query "zzz"`
- **THEN** 输出 `[]` 并退出 0

#### Scenario: 参数错误

- **WHEN** 用户运行 `--playlist-tracks Road --query " "` 或 `--query x --stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 历史与统计命令行条数限制

命令行 SHALL 支持 `--limit <N>` 修饰旗标，可配合 `--history`、`--history-json`、`--top-played`、`--top-played-json` 以及只读列表模式 `--list-tracks`（含 `--export-out` 导出）、`--list-tracks-json`、`--search`（含 `--export-out` 导出）、`--search-json`、`--queue-tracks`、`--queue-json`、`--playlist-tracks`、`--playlist-tracks-json` 使用：只输出（及导出）排序 / 过滤后的前 N 条（N 为正整数），摘要计数与 JSON 数组为截断后的数量；未提供时行为不变。N 非正整数、`--limit` 未搭配上述模式或与其他一次性模式同用时 SHALL 以退出码 2 退出并输出可读错误；SHALL NOT 修改持久化数据。

#### Scenario: 限制最近播放条数

- **WHEN** 最近播放历史含 3 首曲目，用户运行 `music-tui --history --limit 2`
- **THEN** 只输出 2 行曲目与 `2 history entries` 并退出 0
- **WHEN** 用户运行 `--history-json --limit 2`
- **THEN** JSON 数组含 2 项

#### Scenario: 排序后截断与导出

- **WHEN** 用户运行 `music-tui --top-played --sort-by-field title --limit 1 --export-out /tmp/t.m3u`
- **THEN** `/tmp/t.m3u` 仅含按标题排序后的第一首曲目，并打印 `Exported 1 tracks to /tmp/t.m3u`

#### Scenario: 列表模式截断

- **WHEN** 用户运行 `--list-tracks --limit 1`、`--list-tracks-json --limit 1`、`--search "s:X" --limit 1`、`--queue-tracks --limit 1` 或 `--playlist-tracks Road --limit 1`
- **THEN** 只输出第一条曲目，摘要计数为 1（`1 tracks` / `Matched 1 tracks`），JSON 数组含 1 项并退出 0
- **WHEN** 用户运行 `--list-tracks --sort-by title --limit 1 --export-out /tmp/one.m3u`
- **THEN** `/tmp/one.m3u` 仅含排序后的第一首曲目并打印 `Exported 1 tracks to /tmp/one.m3u`

#### Scenario: 非法条数

- **WHEN** 用户传入 `--history --limit 0`、`--history --limit -1`、`--limit 2`（未搭配模式）、`--stats --limit 2` 或 `--search-queue x --limit 2`
- **THEN** 以 2 退出并输出可读错误
