## MODIFIED Requirements

### Requirement: 曲库列表排序

命令行 SHALL 允许 `--list-tracks` 与 `--list-tracks-json` 配合 `--sort-by <字段>`（`artist_album`、`title`、`album`、`year`、`duration`、`format`、`added`、`genre`）：按共享曲库排序语义对整库排序后再输出文本行 / JSON 数组 / M3U 导出（`--export-out`），摘要计数不变；`genre` 按曲风名升序且缺失曲风排最后；未给 `--sort-by` 时保持曲库默认顺序。未知 `--sort-by` 字段或与不支持的模式配对 SHALL 以 2 退出并输出可读错误。

#### Scenario: 标题排序列表

- **WHEN** 曲库含 Alpha、Beta、Gamma（默认顺序不同），用户运行 `music-tui --list-tracks --sort-by title`
- **THEN** 输出按标题排序的三行并以 `3 tracks` 结尾且退出 0

#### Scenario: 曲风排序列表

- **WHEN** 曲库含曲风为 Jazz、Rock 与缺失曲风的曲目，用户运行 `music-tui --list-tracks --sort-by genre`
- **THEN** 输出顺序为 Jazz、Rock、缺失曲风

#### Scenario: JSON 排序与导出

- **WHEN** 用户运行 `--list-tracks-json --sort-by title` 或 `--list-tracks --sort-by title --export-out /tmp/all.m3u`
- **THEN** JSON 数组 / M3U 文件按标题顺序包含全部曲目

#### Scenario: 参数错误

- **WHEN** 用户运行 `--list-tracks --sort-by nope` 或 `--sort-by title --stats`
- **THEN** 以 2 退出并输出可读错误
