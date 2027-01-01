# 设计

## 决策

- 在 `internal/store/listening_stats.go` 新增 `ListeningStatsAlbumTracks(rows, tracks, query)`：先调用 `AggregateListeningStats` 取得按播放次数排序的 `TopAlbums`，再按与聚合相同的 key（`strings.ToLower(ListeningStatsAlbumLabel(tr)) + "\x00" + strings.ToLower(ListeningStatsArtistLabel(tr))`）收集每张专辑的已播放曲目，专辑按排行顺序输出，组内按播放次数降序、标题升序、ID 升序（与 `ListeningStatsArtistTracks` 相同的比较器）。
- CLI 参数与校验与 `--listening-stats-export-artists` 完全对称：新增字符串字段 `listeningStatsExportAlbums`，允许 `--csv` / `--absolute` / `--dry-run` 目标、拒绝与另两个导出同用。
- `runListeningStatsExportAlbums` 与 `runListeningStatsExportArtists` 结构一致，错误前缀 `music-tui: export listening stats albums:`，成功行 `Exported N tracks to <路径>`，`--dry-run` 行 `Would export N tracks to <路径>`。

## 备选方案

- 复用 `--listening-stats-export-artists` 加一个 `--by album` 修饰：破坏现有旗标语义，放弃。

## 文档职责

- 行为契约：`openspec/specs/cli-launcher/spec.md`。
- 用户文档：`README.md` 命令行表与 `--help` 文本。
- 变更记录：`CHANGELOG.md`。
