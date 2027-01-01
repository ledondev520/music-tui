## ADDED Requirements

### Requirement: 移除歌单缺失曲目命令行

命令行 SHALL 支持一次性模式 `--remove-missing-from-playlist <歌单名>` 与 `--remove-missing-from-all-playlists`：删除歌单中曲目 ID 已不在曲库的孤立行；单个歌单打印 `Removed <N> missing tracks from <歌单名>`，全部模式打印每个有缺失的歌单一行并输出汇总 `Removed <N> missing tracks from <M> playlists`；`--dry-run` 分别只打印 `Would remove <N> missing tracks from <歌单名>` 与 `Would remove <N> missing tracks from <M> playlists` 预览且不写库；未知歌单退出 1；歌单名为空、与其它一次性模式组合时退出 2；帮助输出 SHALL 列出这两个选项。

#### Scenario: 移除单个歌单缺失曲目

- **WHEN** 歌单 Road 含 2 首仍在曲库的曲目与 1 首已删除曲目的孤立行，用户运行 `--remove-missing-from-playlist Road`
- **THEN** 孤立行被删除且输出 `Removed 1 missing tracks from Road`

#### Scenario: 全部歌单清理与预演

- **WHEN** Road 与 Mix 各含 1 条缺失行，用户运行 `--remove-missing-from-all-playlists --dry-run`
- **THEN** 输出 `Would remove 2 missing tracks from 2 playlists` 且不写库

#### Scenario: 非法输入

- **WHEN** 用户运行 `--remove-missing-from-playlist ""` 或 `--remove-missing-from-playlist Road --stats`
- **THEN** 退出 2 并向标准错误输出可读错误
