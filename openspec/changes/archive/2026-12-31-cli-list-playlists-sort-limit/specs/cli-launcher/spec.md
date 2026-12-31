## ADDED Requirements

### Requirement: 歌单列表排序截断命令行

命令行 SHALL 允许 `--list-playlists` 与 `--list-playlists-json` 配合 `--limit <N>` 与 `--sort-by <字段>`：字段 SHALL 为 `name`（名称不区分大小写升序，收藏歌单排最前）、`tracks`（曲目数降序，相同保持显示顺序）、`duration`（总时长降序，相同保持显示顺序）或 `added`（创建时间升序，相同保持显示顺序）；排序后截断为前 N 条，文本行与 JSON 数组均为排序截断后的结果；未给 `--sort-by` 时保持收藏在前的显示顺序。未知字段、非正整数 `--limit` 或与其他一次性模式配对 SHALL 以 2 退出并输出可读错误，且不得修改持久化数据。

#### Scenario: 按曲目数排序并截断

- **WHEN** 收藏（1 首）、Road（3 首）与 Empty（0 首）存在，用户运行 `--list-playlists --sort-by tracks --limit 2`
- **THEN** 依次输出 Road 与收藏两行（曲目数降序）并以 0 退出
- **WHEN** 用户运行 `--list-playlists-json --sort-by name`
- **THEN** JSON 数组按名称升序排列（收藏仍排最前）全部歌单

#### Scenario: 默认顺序与 limit

- **WHEN** 用户运行 `--list-playlists --limit 1`
- **THEN** 只输出显示顺序的第一个歌单（收藏）并退出 0

#### Scenario: 参数错误

- **WHEN** 用户运行 `--list-playlists --sort-by nope`、`--list-playlists-json --limit 0` 或 `--list-playlists --sort-by name --stats`
- **THEN** 以 2 退出并输出可读错误
