## ADDED Requirements

### Requirement: 缺失文件报告导出

命令行 SHALL 允许 `--export-out <路径>` 与 `--missing-files` 或 `--missing-files-json` 同用：把 `--query` 过滤、`--sort-by` 排序、`--limit` 截断后的缺失曲目按既有导出格式写出（默认 M3U；`--csv` 为共享 CSV 头部；`--absolute` 可配合 M3U），成功打印 `Exported N tracks to <路径>`，`--dry-run` 打印 `Would export N tracks to <路径>` 且不写文件；清单为空时写出仅含 `#EXTM3U` 头的文件（CSV 仅含表头）。`--export-out` 单独使用或不与受支持模式同用仍 SHALL 以退出码 2 报错。

#### Scenario: 导出缺失文件为 M3U

- **WHEN** 曲库有两首缺失曲目，用户运行 `--missing-files --export-out /tmp/missing.m3u`
- **THEN** 文件包含这两首曲目并打印 `Exported 2 tracks to /tmp/missing.m3u`

#### Scenario: CSV 与 dry-run

- **WHEN** 用户运行 `--missing-files-json --export-out /tmp/missing.csv --csv --dry-run`
- **THEN** 打印 `Would export 2 tracks to /tmp/missing.csv` 且不创建文件
