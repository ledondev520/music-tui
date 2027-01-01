## ADDED Requirements

### Requirement: 收藏歌单导出

命令行 SHALL 允许 `--list-favorites` 与 `--list-favorites-json` 搭配 `--export-out <路径>`：先按 `--query` 过滤、`--sort-by` 排序并 `--limit` 截断收藏歌单曲目，再写出文件——默认扩展 M3U（`--absolute` 写绝对路径），`--csv` 写 CSV（与 `--absolute` 互斥）；`--dry-run` SHALL 只打印 `Would export N tracks to <路径>` 且不写文件，成功时打印 `Exported N tracks to <路径>`；收藏为空时 M3U 只含 `#EXTM3U` 头、CSV 只含表头。`--export-out` 缺少路径或与其他模式组合时退出 2。

#### Scenario: 导出收藏为 M3U

- **WHEN** 收藏歌单含两首曲目，用户运行 `--list-favorites --export-out /tmp/fav.m3u`
- **THEN** 写出扩展 M3U 并输出 `Exported 2 tracks to /tmp/fav.m3u`

#### Scenario: CSV 与预览

- **WHEN** 用户运行 `--list-favorites --export-out /tmp/fav.csv --csv --dry-run`
- **THEN** 输出 `Would export 2 tracks to /tmp/fav.csv` 且不创建文件
- **WHEN** 同时给出 `--csv` 与 `--absolute`
- **THEN** 退出 2 并提示不能组合
