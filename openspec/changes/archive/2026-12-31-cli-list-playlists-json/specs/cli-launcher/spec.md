## ADDED Requirements

### Requirement: 歌单列表 JSON 输出

命令行 SHALL 支持 `--list-playlists-json`：按 `--list-playlists` 相同的显示顺序输出 JSON 数组（空库为空数组 `[]`），每项含 `id`、`name`、`tracks`（仍在曲库中的曲目数）、`duration_ms`（曲目总时长毫秒）与 `favorites`（是否为内置收藏歌单，布尔值）。该模式与其他一次性模式（包括 `--list-playlists`）互斥，冲突时以退出码 2 退出。

#### Scenario: 输出歌单数组

- **WHEN** 数据库含内置收藏与歌单 Road（2 首曲目，总时长 600000 毫秒）且用户运行 `--list-playlists-json`
- **THEN** 输出可解析的 JSON 数组，首项为 `favorites` 且 `favorites` 为 true
- **AND** Road 项的 `tracks` 为 2 且 `duration_ms` 为 600000

#### Scenario: 空库输出空数组

- **WHEN** 数据库没有歌单且用户运行 `--list-playlists-json`
- **THEN** 输出 `[]`

#### Scenario: 互斥报错

- **WHEN** 用户同时传入 `--list-playlists-json` 与 `--list-playlists` 或其他一次性模式
- **THEN** 以 2 退出并输出可读错误
