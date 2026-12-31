## ADDED Requirements

### Requirement: M3U 导出路径绝对化

命令行 SHALL 支持修饰旗标 `--absolute`：配合会写出 M3U 文件的模式（`--export-playlist`、`--search`（带 `--export-out`）、`--history`、`--top-played`、`--export-queue`、`--export-all-playlists`）时，导出的每条非空曲目路径 SHALL 经 `filepath.Abs` 规范化为绝对路径后写入文件，仅影响导出文件内容，SHALL NOT 修改数据库或持久化队列。单独出现或与不写出 M3U 的模式（如 `--stats`、`--queue-tracks`、`--playlist-add`）同时提供时 SHALL 以退出码 2 退出并输出可读错误；帮助输出 SHALL 列出该选项。

#### Scenario: 绝对路径导出歌单

- **WHEN** 歌单 Road 含相对路径曲目 `music/a.mp3`，用户运行 `music-tui --export-playlist Road --export-out /tmp/road.m3u --absolute`
- **THEN** `/tmp/road.m3u` 中该曲目路径为当前工作目录下的绝对路径
- **AND** 曲库与歌单中的原始路径保持不变

#### Scenario: 不支持的模式组合

- **WHEN** 用户运行 `--stats --absolute` 或单独运行 `--absolute`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 按查询导出歌单命令行

`--export-playlist <名称>` SHALL 支持修饰旗标 `--query <查询>`：仅把歌单中按与 `--search` 相同的查询语义匹配该查询的曲目按歌单顺序写入导出的 M3U，摘要 `Exported N tracks to <路径>` 的 N 为筛选后的数量；无匹配时写出仅含 `#EXTM3U` 头的文件并打印 `Exported 0 tracks to <路径>`。`--query` 为空白、未配合 `--export-playlist` 且未配合 `--playlist-add-search` / `--playlist-remove-search` 时 SHALL 以退出码 2 退出；与 `--playlist-add-search` / `--playlist-remove-search` 同时提供时仍为参数错误（退出 2）。

#### Scenario: 按查询筛选导出

- **WHEN** 歌单 Road 含 Alpha 与 Beta，用户运行 `music-tui --export-playlist Road --export-out /tmp/road.m3u --query "t:alpha"`
- **THEN** 导出文件只包含 Alpha，打印 `Exported 1 tracks to /tmp/road.m3u` 并退出 0

#### Scenario: 无匹配与非法组合

- **WHEN** 查询不匹配歌单中任何曲目时按查询导出
- **THEN** 导出文件只有 `#EXTM3U` 头并打印 `Exported 0 tracks to <路径>`
- **WHEN** 用户运行 `--export-playlist Road --query " "` 或 `--stats --query x`
- **THEN** 以 2 退出并输出可读错误
