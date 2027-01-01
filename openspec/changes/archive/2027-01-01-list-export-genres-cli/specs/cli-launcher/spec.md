## ADDED Requirements

### Requirement: 曲风分组列表命令行

命令行 SHALL 支持只读模式 `--list-genres` / `--list-genres-json`：按曲风标签（清理控制字符与首尾空白、大小写不敏感合并，空曲风曲目不计入）聚合曲库。文本每组输出 `曲风<TAB>艺术家数<TAB>曲目数<TAB>总时长毫秒<TAB>最佳格式`，摘要行 `<N> genres`；JSON 数组每项含 `genre`、`artists`、`tracks`、`duration_ms`、`best_format`（空曲库或无曲风标签时为 `[]`）。默认按曲风名（大小写不敏感）升序；`--sort-by` 支持 `name`、`artists`（降序）、`tracks`（降序）、`duration`（降序），同值保持原顺序。

#### Scenario: 列出曲风

- **WHEN** 曲库含 Jazz（Miles 两首、John 一首）与 rock（Bill 一首）曲风，另有曲风为空的曲目，用户运行 `music-tui --list-genres`
- **THEN** 输出 `Jazz<TAB>2<TAB>3<TAB>…<TAB>FLAC` 与 `rock<TAB>1<TAB>1<TAB>…<TAB>MP3` 两行及摘要 `2 genres`，空曲风曲目不出现
- **WHEN** 用户运行 `music-tui --list-genres-json --sort-by tracks --limit 1`
- **THEN** 输出单元素 JSON 数组且 `genre` 为 `Jazz`、`tracks` 为 3

### Requirement: 曲风分组批量导出命令行

命令行 SHALL 支持 `--export-genres [--export-dir <目录>]`（默认 `<数据目录>/exports`）：为每种曲风写出一个文件 `<曲风>.m3u`（`--csv` 时为 `<曲风>.csv` 并写出共享 CSV 表头），文件名为经安全化处理后的曲风名；已存在同名文件 SHALL NOT 覆盖并追加 `-2`、`-3` 等后缀。完成后打印 `Exported N genres to <目录>` 并退出 0；`--dry-run` SHALL 不创建文件或目录并打印 `Would export N genres to <目录>`。规则与修饰旗标同专辑/艺术家批量导出。

#### Scenario: 导出曲风分组

- **WHEN** 曲库含 Jazz（3 首曲目）与 rock（1 首），用户运行 `music-tui --export-genres --export-dir /tmp/out`
- **THEN** 生成 `Jazz.m3u`（含 3 首曲目）与 `rock.m3u`，打印 `Exported 2 genres to /tmp/out` 并退出 0
- **WHEN** 再次运行同一命令且目录已有同名文件
- **THEN** 写出 `Jazz-2.m3u` 等新文件，原文件保持不变
- **WHEN** 用户运行 `--export-genres --export-dir /tmp/out --csv --dry-run`
- **THEN** 打印 `Would export 2 genres to /tmp/out` 且不创建文件

### Requirement: 曲风分组查询排序与约束

`--list-genres`、`--list-genres-json` 与 `--export-genres` SHALL 支持 `--query <查询>`（按曲风名与成员艺术家名以共享子串分词规则过滤）与 `--limit <N>`（先过滤、排序再截断），导出模式另支持 `--absolute` 与 `--csv`；`--export-dir` SHALL 可配合 `--export-all-playlists`、`--export-albums`、`--export-artists` 或 `--export-genres`。未知 `--sort-by` 字段、负 `--limit`、空白 `--query`、单独使用 `--export-dir` 或与其他一次性模式同用 SHALL 以退出码 2 退出并输出可读错误；三种模式与其他模式互斥；帮助输出 SHALL 列出 `--list-genres`、`--list-genres-json` 与 `--export-genres`。

#### Scenario: 查询与非法参数

- **WHEN** 用户运行 `music-tui --list-genres --query miles`
- **THEN** 只输出 Jazz 一行，摘要为 `1 genres`
- **WHEN** 用户运行 `--list-genres --sort-by artist`、`--export-genres --limit 0`、`--list-genres --query " "` 或 `--list-genres --stats`
- **THEN** 以 2 退出并输出可读错误
