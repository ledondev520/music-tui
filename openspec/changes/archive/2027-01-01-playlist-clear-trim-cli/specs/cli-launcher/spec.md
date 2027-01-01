## ADDED Requirements

### Requirement: 清空与截断歌单命令行

命令行 SHALL 支持一次性模式 `--clear-playlist <歌单名>` 与 `--trim-playlist <歌单名> --to-position <下标>`：`--clear-playlist` 清空指定歌单全部曲目并打印 `Cleared <N> tracks from <歌单名>`；`--trim-playlist` 移除歌单从 0 起始下标 `下标` 及之后的全部曲目（下标小于 0 视为清空，超过歌单长度时移除 0 首）并打印 `Removed <N> tracks from <歌单名>`；两者 `--dry-run` 分别只打印 `Would clear <N> tracks from <歌单名>` 与 `Would remove <N> tracks from <歌单名>` 且不写库；未知歌单退出 1；歌单名为空、`--trim-playlist` 缺少 `--to-position`、下标为负或与其他一次性模式组合时退出 2；帮助输出 SHALL 列出这两个选项。

#### Scenario: 清空歌单与预演

- **WHEN** 歌单 Road 含 3 首曲目，用户运行 `--clear-playlist Road`
- **THEN** 歌单变为空且输出 `Cleared 3 tracks from Road`
- **WHEN** 用户运行 `--clear-playlist Road --dry-run`
- **THEN** 输出 `Would clear 3 tracks from Road` 且歌单不变

#### Scenario: 截断歌单尾部

- **WHEN** 歌单 Road 含 A、B、C、D，用户运行 `--trim-playlist Road --to-position 2`
- **THEN** 仅保留 A、B 且输出 `Removed 2 tracks from Road`

#### Scenario: 非法输入

- **WHEN** 用户运行 `--trim-playlist Road`（缺少 `--to-position`）、`--trim-playlist Road --to-position -1` 或 `--clear-playlist Road --stats`
- **THEN** 退出 2 并向标准错误输出可读错误
