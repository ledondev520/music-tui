## ADDED Requirements

### Requirement: 专辑与艺术家批量导出命令行

命令行 SHALL 支持 `--export-albums` 与 `--export-artists`（均可配合 `--export-dir <目录>`，默认 `<数据目录>/exports`）：分别按与 TUI 专辑视图相同的专辑分组键、以及曲目艺术家（回退专辑艺术家）分组，为每个分组写出一个扩展 M3U 文件。专辑文件名为 `<艺术家> - <专辑>.m3u`（空专辑名使用 `Unknown Album`），艺术家文件名为 `<艺术家>.m3u`，均经安全化文件名处理；已存在同名文件时 SHALL NOT 覆盖并追加 `-2`、`-3` 等后缀。完成后分别打印 `Exported N albums to <目录>` / `Exported N artists to <目录>` 并退出 0。

#### Scenario: 导出专辑分组

- **WHEN** 曲库含 Miles 的专辑 Kind（两首）与 Bill 的专辑 Portrait（一首），用户运行 `music-tui --export-albums --export-dir /tmp/out`
- **THEN** 生成 `Miles - Kind.m3u`（含两首曲目）与 `Bill - Portrait.m3u`，打印 `Exported 2 albums to /tmp/out` 并退出 0
- **WHEN** 再次运行同一命令
- **THEN** 新文件写为 `Miles - Kind-2.m3u` 等，原文件保持不变

#### Scenario: 导出艺术家分组与空曲库

- **WHEN** 用户运行 `music-tui --export-artists --export-dir /tmp/out`
- **THEN** 生成 `Miles.m3u`（含其全部 3 首曲目）与 `Bill.m3u`，打印 `Exported 2 artists to /tmp/out` 并退出 0
- **WHEN** 曲库为空时运行 `--export-albums --export-dir /tmp/out`
- **THEN** 不写出文件，打印 `Exported 0 albums to /tmp/out` 并退出 0

### Requirement: 分组批量导出修饰旗标

`--export-albums` 与 `--export-artists` SHALL 支持 `--query <查询>`（按分组字段以共享子串分词规则过滤，艺术家同时匹配成员专辑名）与 `--limit <N>`（先过滤、排序再截断），以及 `--absolute`（绝对路径 M3U）、`--csv`（写出共享表头 CSV，扩展名 `.csv`）与 `--dry-run`（校验后不创建文件或目录，打印 `Would export N albums to <目录>` / `Would export N artists to <目录>`）。`--export-dir` SHALL 可配合 `--export-all-playlists`、`--export-albums` 或 `--export-artists` 使用。`--sort-by` 候选分别为专辑 `artist`、`album`、`tracks`、`duration` 与艺术家 `name`、`albums`、`tracks`、`duration`，决定写出顺序。

#### Scenario: 过滤排序截断与试运行

- **WHEN** 用户运行 `music-tui --export-albums --export-dir /tmp/out --query kind --sort-by tracks --limit 1 --dry-run`
- **THEN** 打印 `Would export 1 albums to /tmp/out`，不创建任何文件
- **WHEN** 用户运行 `music-tui --export-artists --export-dir /tmp/out --csv`
- **THEN** 生成 `Miles.csv` 与 `Bill.csv`，首行为共享 CSV 表头

### Requirement: 分组批量导出参数约束

未知 `--sort-by` 字段、负 `--limit`、空白 `--query`、单独使用 `--export-dir` 或与其他一次性模式同用 SHALL 以退出码 2 退出并输出可读错误；`--export-albums` 与 `--export-artists` 与其他模式互斥；帮助输出 SHALL 列出两个新选项。

#### Scenario: 参数错误与互斥

- **WHEN** 用户运行 `--export-albums --sort-by name`、`--export-artists --limit 0`、`--export-albums --list-albums`、`--export-dir /tmp/out`（未配合任何导出模式）或 `--export-artists --stats`
- **THEN** 以 2 退出并输出可读错误
