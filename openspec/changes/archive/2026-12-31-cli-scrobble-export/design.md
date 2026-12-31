# Design: 导出播放历史为离线 scrobble 记录

## 关键决策

- **复用 `RecentTrackEntries(0)`**：返回每曲最新播放时间（newest first），按 `PlayedAt` 升序稳定重排得到 oldest first 的 `RecentEntry` 切片；零值时间排在最前（稳定保持原顺序）或不参与？——`RecordPlayAt` 总写入真实时间，测试中可能为零；统一用 `sort.SliceStable` 比较 `PlayedAt.Before`。
- **字段清洗**：艺术家用 `cliTrackArtist`（为空回退专辑艺术家 → 与 `--history` 一致？`--history` 使用 `cliTrackArtist`，其回退 AlbumArtist；专辑用 `SanitizeDisplayText`，空为保持空串（scrobble 允许空专辑有时用空字符串）。
- **文本输出**：`fmt.Fprintf("%s\t%s\t%s\t%s\n", artist, title, album, playedAt.UTC().Format(time.RFC3339))`；零值时间用 `-`（与 `--history` 一致）。
- **JSON 结构 `scrobbleJSONEntry`**：`artist`, `title`, `album`, `played_at`（用 `jsonTimePtr`）。

## 备选方案

- 直接复用 `--history-json`：字段较少且顺序相反，外部工具不兼容，放弃。
