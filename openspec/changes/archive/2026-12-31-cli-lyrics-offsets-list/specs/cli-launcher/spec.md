## ADDED Requirements

### Requirement: 歌词偏移列表命令行

命令行 SHALL 支持 `--list-lyrics-offsets`：打开本地数据库后读取所有 `lyrics_offset.` 前缀设置，按曲目路径升序为仍在曲库中的曲目打印 `曲目路径<TAB>偏移毫秒<TAB>带符号秒数`（秒数为一位小数，如 `+1.5s`、`-0.5s`），并最后打印 `<N> lyrics offsets`（N 为打印行数）；曲目已不在曲库的孤立偏移跳过，无偏移时只打印 `0 lyrics offsets` 并退出 0。该模式 SHALL NOT 启动 TUI、初始化音频或修改数据；与其他一次性模式同用时以退出码 2 退出；读写失败时输出可读错误并以 1 退出。

#### Scenario: 列出歌词偏移

- **WHEN** 曲库含 `/m/a.mp3`（偏移 +1500 毫秒）与 `/m/b.mp3`（偏移 -500 毫秒），用户运行 `music-tui --list-lyrics-offsets`
- **THEN** 标准输出依次打印 `/m/a.mp3<TAB>1500<TAB>+1.5s` 与 `/m/b.mp3<TAB>-500<TAB>-0.5s`
- **AND** 最后一行打印 `2 lyrics offsets` 并退出 0

#### Scenario: 空列表与孤立偏移

- **WHEN** 没有歌词偏移设置时运行 `--list-lyrics-offsets`
- **THEN** 只打印 `0 lyrics offsets` 并退出 0
- **WHEN** 某偏移键指向不在曲库的曲目 ID
- **THEN** 该键不出现在输出与计数中

#### Scenario: 模式冲突

- **WHEN** 同时传入 `--list-lyrics-offsets` 与 `--clear-lyrics-offsets` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 歌词偏移 JSON 列表命令行

命令行 SHALL 支持 `--list-lyrics-offsets-json`：输出 JSON 数组（无偏移为 `[]`），每项含 `track_id`、`path`（曲目不在曲库时为 `null`）与 `offset_ms`（无法解析的值为 0）；按曲目路径升序排列，路径为 `null` 的项排在最后并按 `track_id` 升序；该模式 SHALL 保留孤立偏移键。与其他一次性模式同用时以退出码 2 退出；读取失败时输出可读错误并以 1 退出；SHALL NOT 启动 TUI 或修改数据。

#### Scenario: 输出歌词偏移 JSON

- **WHEN** 曲库含 `/m/a.mp3` 且其偏移为 1500，另有偏移键指向不存在曲目 `ghost`（偏移 -500），用户运行 `music-tui --list-lyrics-offsets-json`
- **THEN** 输出 2 项：首项 `track_id` 为 `/m/a.mp3` 对应曲目 ID、`path` 为 `/m/a.mp3`、`offset_ms` 为 1500；次项 `track_id` 为 `ghost`、`path` 为 `null`、`offset_ms` 为 -500

#### Scenario: 无偏移与模式冲突

- **WHEN** 没有歌词偏移设置时运行 `--list-lyrics-offsets-json`
- **THEN** 输出 `[]` 并退出 0
- **WHEN** 同时传入 `--list-lyrics-offsets-json` 与 `--list-lyrics-offsets` 或 `--stats`
- **THEN** 以 2 退出并输出可读错误
