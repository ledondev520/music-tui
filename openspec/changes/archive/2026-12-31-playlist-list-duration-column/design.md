# Design

- SQL：`SELECT p.id, p.name, p.created_at, COUNT(t.id), COALESCE(SUM(t.duration_ms), 0) FROM playlists p LEFT JOIN playlist_tracks pt ... LEFT JOIN tracks t ... GROUP BY ...`；Scan 增加 `&durationMs int64`，`p.TotalDuration = time.Duration(durationMs) * time.Millisecond`。
- 渲染：在 `renderPlaylistListLevel` 逐行计算 `countStr := fmt.Sprintf(T("playlist_track_count"), pl.TrackCount)`；若 `pl.TotalDuration > 0`，`countStr += " · " + formatQueueTotalDuration(pl.TotalDuration)`（若 `formatQueueTotalDuration` 返回空则不加）。直接在 `render_tab_playlist.go` 与 legacy 测试参考实现两处保持一致（或抽出 `playlistListCountText(pl)` 辅助并让测试参考调用它，避免漂移：legacy 测试应保持独立的旧实现？该测试用于验证优化后的直写路径与旧路径字节一致；将其参考实现也更新为调用相同文本辅助更稳妥，或内联同样逻辑）。
- `refreshPlListMaxColW`：对每个 pl 计算刚渲染的完整计数文本宽度（含时长后缀），取最大。
- `golden_test.go` 的 `playlist-list` 用例给两个歌单加 `TotalDuration`（如 Favorites 3 首 12:34、Late Night 2 首 45:00），并设置 `plListMaxColW` 与计算一致。`golden` 的 playlist-list 快照更新。
- 无新 i18n 键（分隔符 `" · "` 与 `formatQueueTotalDuration` 复用）。

## Verification

- `internal/store/playlist_test.go`：`GetPlaylists` 返回正确 TotalDuration，空歌单 0，缺失曲目不计入。
- `internal/tui/playlist_list_duration_test.go`：渲染包含 `3 tracks · 12:34`，小时格式，零时长不显示后缀，窄宽度不超宽。
- 刷新 golden；全套门禁；`openspec validate --all --strict`。
