## ADDED Requirements

### Requirement: 曲库列表命令行

命令行 SHALL 支持 `--list-tracks` 与 `--list-tracks-json`：前者按曲库默认顺序打印每首曲目一行 `艺术家<TAB>标题<TAB>路径`（艺术家为空回退专辑艺术家）并以 `<N> tracks` 结尾；后者输出同顺序 JSON 数组（空曲库为 `[]`），每项含 `id`、`artist`、`title`、`path`、`duration_ms`、`format`（未知为 `Unknown`）。`--list-tracks` 可配合 `--export-out <路径>` 导出整库 M3U 并打印 `Exported N tracks to <路径>`（`--absolute` 写绝对路径）。两模式只读且与其他一次性模式互斥（退出 2）；数据库读失败以 1 退出。

#### Scenario: 文本列表

- **WHEN** 曲库含 X/Alpha（`/m/a.mp3`）与 Comp Artist/Gamma（`/m/c.mp3`），用户运行 `music-tui --list-tracks`
- **THEN** 输出两行 `艺术家<TAB>标题<TAB>路径` 与 `2 tracks` 并以 0 退出

#### Scenario: JSON 列表

- **WHEN** 空曲库时运行 `--list-tracks-json`
- **THEN** 输出 `[]` 并以 0 退出

#### Scenario: 导出整库 M3U

- **WHEN** 用户运行 `--list-tracks --export-out /tmp/all.m3u --absolute`
- **THEN** 写出包含全部曲目绝对路径的 M3U 文件并打印 `Exported 2 tracks to /tmp/all.m3u`

#### Scenario: 互斥

- **WHEN** 用户同时传入 `--list-tracks` 与 `--stats`、或 `--list-tracks-json` 与 `--list-tracks`
- **THEN** 以 2 退出并输出可读错误
