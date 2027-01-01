# 设计

## 决策

- 把 `listeningStatsGoGroupKind` 扩展 `listeningStatsGroupGenre`：`listeningStatsSelectableLen` 加上 `len(TopGenres)`；`listeningStatsCursorBodyRow` 在专辑区块后加上 "Top genres" 标题行偏移；`listeningStatsCursorGroup` 解析曲风行（`genre` 字段）；`listeningStatsGroupMatch` 用 `listeningStatsGenreMatch(genre)`（大小写不敏感比较 `ListeningStatsGenreLabel(tr)`）；`listeningStatsGroupExportName` 对曲风返回曲风名。现有组行操作（播放/入队/导出/加入歌单/信息/整组收藏）因此自动覆盖曲风行。
- 渲染层 `Top genres` 行改用 `listeningStatsGenreFavorite` 与选中样式。
- `store.ListeningStatsGenreTracks(rows, tracks, query)` 与 `ListeningStatsAlbumTracks` 同构：按 `AggregateListeningStats` 的 `TopGenres` 顺序，以 `strings.ToLower(ListeningStatsGenreLabel(tr))` 分桶，桶内按 plays desc、title asc、ID asc。
- CLI 参数校验与 `--listening-stats-export-albums` 对称，冲突时退出 2。

## 备选方案

- 曲风保持只读只加 CLI 导出：两端口径不一致，放弃。

## 文档职责

- 行为契约：`openspec/specs/playback-history/spec.md`、`openspec/specs/library-browsing/spec.md`、`openspec/specs/cli-launcher/spec.md`。
- 用户文档：`README.md` 收听统计行与命令行表。
- 变更记录：`CHANGELOG.md`。
