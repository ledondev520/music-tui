## ADDED Requirements

### Requirement: 批量导出跳过未变化文件

CLI 批量导出模式（`--export-all-playlists`、`--export-albums`、`--export-artists`、`--export-genres`）SHALL 在写入前检查基础文件名的目标文件：若该文件已存在且其内容与本次待写内容逐字节相同，SHALL 直接跳过写入并复用该文件，不创建新的数字后缀副本；内容不同或文件不存在时按既有规则写入（已存在且内容不同的同名文件不覆盖并追加 `-2`、`-3` 等后缀）。摘要行与 `--dry-run` 输出仍按导出分组数计数，内容不变。该规则 SHALL NOT 修改已有的 `--export-playlist` 等单文件导出覆盖行为。

#### Scenario: 重复导出不产生副本

- **WHEN** 用户运行 `music-tui --export-albums --export-dir /tmp/out` 后未改动曲库再次运行同一命令
- **THEN** 不生成 `-2` 后缀文件，原文件保持不变
- **WHEN** 曲库中某专辑新增一首曲目后再次运行
- **THEN** 该专辑写出带 `-2` 后缀的新文件，其他未变化专辑不再产生新副本
