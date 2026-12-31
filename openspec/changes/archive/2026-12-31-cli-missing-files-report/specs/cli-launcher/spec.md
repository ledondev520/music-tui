## ADDED Requirements

### Requirement: 缺失文件报告命令行

命令行 SHALL 支持 `--missing-files`：打开本地数据库后按曲库默认顺序检查每首曲目路径是否存在于文件系统，为每个缺失文件向标准输出打印一行 `艺术家<TAB>标题<TAB>路径`（艺术家为空时回退专辑艺术家），最后打印 `<N> missing files` 并退出 0；全部存在或曲库为空时只打印 `0 missing files`。该模式只读，SHALL NOT 修改数据、启动 TUI 或初始化音频；与其他一次性模式同时提供时 SHALL 以退出码 2 退出并输出可读错误；读取数据库失败时 SHALL 输出可读错误并以 1 退出；帮助输出 SHALL 列出该选项。

#### Scenario: 报告缺失文件

- **WHEN** 曲库含 3 首曲目，其中 2 首路径对应的文件已不存在，用户运行 `music-tui --missing-files`
- **THEN** 标准输出按曲库顺序打印这 2 首的 `艺术家<TAB>标题<TAB>路径` 行，末行打印 `2 missing files` 并退出 0

#### Scenario: 无缺失与冲突

- **WHEN** 曲库中全部文件都存在时运行 `--missing-files`
- **THEN** 只打印 `0 missing files` 并退出 0
- **WHEN** 用户同时提供 `--missing-files` 与 `--stats` 或 `--missing-files-json`
- **THEN** 以 2 退出并输出可读错误

### Requirement: 缺失文件报告 JSON 命令行

命令行 SHALL 支持 `--missing-files-json`：输出 JSON 数组（无缺失或无曲目时为 `[]`），每项含 `id`、`artist`（为空回退专辑艺术家并清理标签）、`title`、`album`、`path`、`format`（未知为 `Unknown`）与 `duration_ms`，顺序与 `--missing-files` 相同，退出 0。该模式只读且与其他一次性模式互斥（退出 2）；读取数据库失败时输出可读错误并以 1 退出；帮助输出 SHALL 列出该选项。

#### Scenario: JSON 输出字段

- **WHEN** 曲库含缺失文件的曲目（标题 `Alpha`，艺术家 `X`，路径 `/m/a.mp3`），用户运行 `music-tui --missing-files-json`
- **THEN** 输出包含一项 `{"id":..., "artist":"X", "title":"Alpha", "album":"", "path":"/m/a.mp3", "format":"Unknown", "duration_ms":0}` 的 JSON 数组

#### Scenario: 无缺失

- **WHEN** 曲库中全部文件都存在时运行 `--missing-files-json`
- **THEN** 输出 `[]` 并退出 0
