## ADDED Requirements

### Requirement: 曲库统计 JSON 输出

命令行 SHALL 支持 `--stats-json`：打开本地数据库后向标准输出打印一个 JSON 对象，包含 `tracks`（曲目总数）、`total_duration_ms`（总时长毫秒）、`total_size_bytes`（文件大小合计字节）、`formats`（格式名到数量的对象，未知格式记为 Unknown）、`playlists`（不含内置收藏的歌单数）与 `history_entries`（播放历史条目数）。`--stats-json` 与其他一次性模式（包括 `--stats`）互斥，冲突时以退出码 2 退出。

#### Scenario: 输出 JSON 统计

- **WHEN** 曲库含 2 首 MP3、1 首 FLAC、1 个普通歌单与 1 条历史记录且用户运行 `--stats-json`
- **THEN** 输出可解析的 JSON 且 `tracks` 为 3、`formats` 为 `{"FLAC":1,"MP3":2}`、`playlists` 为 1、`history_entries` 为 1
- **AND** `total_duration_ms` 与 `total_size_bytes` 等于各曲目时长与大小之和

#### Scenario: 空库输出

- **WHEN** 曲库为空且用户运行 `--stats-json`
- **THEN** 输出 JSON 且 `tracks` 为 0、`formats` 为空对象、其余计数为 0

#### Scenario: 互斥报错

- **WHEN** 用户同时传入 `--stats-json` 与 `--stats` 或任意其他一次性模式
- **THEN** 命令以 2 退出并输出可读错误
