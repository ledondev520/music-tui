## ADDED Requirements

### Requirement: 按歌单批量收藏与取消收藏命令行

命令行 SHALL 支持一次性模式 `--favorite-playlist <歌单名>` 与 `--unfavorite-playlist <歌单名>`：把指定歌单的全部曲目加入 / 移出内置收藏歌单（仅统计成员关系发生变化的曲目），分别打印 `Favorited <N> tracks` / `Unfavorited <N> tracks`；`--dry-run` 只打印 `Would favorite <N> tracks` / `Would unfavorite <N> tracks` 且不写库；未知歌单退出 1；歌单名为空、同时给出两者或与 `--favorite` / `--unfavorite` / `--favorite-search` / `--unfavorite-search` 及其他一次性模式组合时退出 2；帮助输出 SHALL 列出这两个选项。

#### Scenario: 按歌单加入收藏

- **WHEN** 歌单 Road 含 A、B，收藏中已有 A，用户运行 `--favorite-playlist Road`
- **THEN** 仅 B 被加入收藏且输出 `Favorited 1 tracks`

#### Scenario: 按歌单移出收藏与预演

- **WHEN** 用户运行 `--unfavorite-playlist Road --dry-run`
- **THEN** 输出 `Would unfavorite <N> tracks` 且收藏不变

#### Scenario: 非法输入

- **WHEN** 用户运行 `--favorite-playlist ""`、`--favorite-playlist Road --unfavorite-playlist Road` 或 `--favorite-playlist Road --stats`
- **THEN** 退出 2 并向标准错误输出可读错误
