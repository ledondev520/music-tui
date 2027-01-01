## ADDED Requirements

### Requirement: 歌单 CSV 导出

命令行 SHALL 支持修饰旗标 `--csv`，只能与 `--export-playlist <名称>` 或 `--playlist-tracks <名称>` 且同时提供 `--export-out <路径>` 时使用，且 SHALL NOT 与 `--absolute` 同用（否则以退出码 2 退出）：把（过滤、排序、截断后的）曲目写出为 UTF-8 CSV 文件并打印 `Exported N tracks to <路径>`（`--dry-run` 只打印 `Would export N tracks to <路径>`）。CSV SHALL 以 `artist,title,album,album_artist,year,track_number,genre,duration_ms,format,path` 为表头，每首曲目一行（年份或音轨号缺失时为空串）；字段包含逗号、双引号或换行时 SHALL 用双引号包裹并把内部双引号转义为两个双引号。`--query`、`--sort-by` 与 `--limit` SHALL 照常生效。

#### Scenario: 导出 CSV 文件

- **WHEN** 歌单含 1 首曲目 Miles / Alpha / Kind（3 分钟），用户运行 `music-tui --export-playlist Road --export-out /tmp/road.csv --csv`
- **THEN** 输出 `Exported 1 tracks to /tmp/road.csv`，文件首行为表头，第二行为 `Miles,Alpha,Kind,,,0,MP3,180000,/m/a.mp3`

#### Scenario: 引号转义与预览

- **WHEN** 曲目标题为 `Hello, "World"` 时导出 CSV
- **THEN** 标题字段写作 `"Hello, ""World"""` 且整行含该转义字段
- **WHEN** 用户追加 `--dry-run`
- **THEN** 输出 `Would export N tracks to <路径>` 且不写文件

#### Scenario: 非法组合

- **WHEN** 用户单独传入 `--csv`、与 `--export-playlist Road`（无 `--export-out`）同用，或与 `--absolute` 同用
- **THEN** 以退出码 2 退出并输出可读错误
