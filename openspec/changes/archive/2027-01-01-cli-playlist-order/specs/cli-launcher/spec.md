## ADDED Requirements

### Requirement: 批量排序与反转歌单列表命令行

命令行 SHALL 支持 `--sort-playlists --sort-by <字段>`：对全部非收藏歌单按 `name`（不区分大小写升序）、`tracks`（曲目数降序）、`duration`（总时长降序）或 `added`（创建时间升序，未知时间排后）排序并持久化顺序（收藏歌单固定首位），`--sort-desc` 反转排序结果，打印 `Sorted N playlists`（`--dry-run` 打印 `Would sort N playlists` 且不写入）。命令行 SHALL 支持 `--reverse-playlists` 反转非收藏歌单顺序并持久化，打印 `Reversed N playlists`（`--dry-run` 打印 `Would reverse N playlists`）。两模式与其他一次性模式互斥；`--sort-playlists` 缺少 `--sort-by` 或字段未知时退出 2。

#### Scenario: 按名称排序并持久化

- **WHEN** 歌单顺序为 Favorites、Zeta、Alpha 且用户运行 `--sort-playlists --sort-by name`
- **THEN** 非收藏歌单顺序变为 Alpha、Zeta 并输出 `Sorted 2 playlists`

#### Scenario: 反转歌单顺序

- **WHEN** 非收藏歌单顺序为 Alpha、Zeta 且用户运行 `--reverse-playlists`
- **THEN** 顺序变为 Zeta、Alpha 并输出 `Reversed 2 playlists`

#### Scenario: 排序字段校验

- **WHEN** 用户只传 `--sort-playlists` 未搭配 `--sort-by`，或 `--sort-by` 字段未知，或与 `--reverse-playlists` 混用
- **THEN** 命令以 2 退出并输出可读错误
