## ADDED Requirements

### Requirement: 歌单曲目 JSON 输出

命令行 SHALL 支持 `--playlist-tracks-json <名称>`：打开本地数据库后按名称查找歌单（`favorites` 不区分大小写对应内置收藏歌单），按歌单顺序输出 JSON 数组（空歌单为 `[]`），每项含 `id`、`artist`（清除控制字符、为空回退专辑艺术家）、`title`、`path`、`duration_ms`（毫秒）与 `format`（未知为 `Unknown`）。名称为空白时以退出码 2 退出；歌单不存在时向标准错误输出可读错误并以 1 退出。该模式与其他一次性模式（含 `--playlist-tracks` 与 `--export-out`）互斥，冲突以退出码 2 退出；SHALL NOT 启动 TUI、初始化音频或修改数据。

#### Scenario: 列出歌单曲目 JSON

- **WHEN** 歌单 Road 含曲目 a（艺术家 X，标题 Alpha，路径 `/m/a.mp3`，MP3）与曲目 c（无艺术家，专辑艺术家 Comp Artist），用户运行 `music-tui --playlist-tracks-json Road`
- **THEN** 输出可解析的 JSON 数组，首项 `id` 为 `a`、`artist` 为 `X`、`title` 为 `Alpha`、`path` 为 `/m/a.mp3`、`format` 为 `MP3`
- **AND** 次项 `id` 为 `c` 且 `artist` 为 `Comp Artist`

#### Scenario: 空歌单与收藏歌单

- **WHEN** 歌单为空时运行 `--playlist-tracks-json Road`
- **THEN** 输出 `[]` 并退出 0
- **WHEN** 用户运行 `--playlist-tracks-json FAVORITES`
- **THEN** 输出内置收藏歌单的曲目数组并退出 0

#### Scenario: 无效名称与互斥报错

- **WHEN** 歌单不存在时运行 `--playlist-tracks-json Missing`
- **THEN** 标准错误输出可读错误并以 1 退出
- **WHEN** 名称为空白或同时传入 `--playlist-tracks`、`--list-playlists`、`--export-out /tmp/x.m3u` 等其他模式
- **THEN** 以 2 退出并输出可读错误
