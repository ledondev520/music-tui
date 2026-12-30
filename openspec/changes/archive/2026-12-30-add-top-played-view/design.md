# Design

## 存储

- `PlayStatEntry{Track library.Track; PlayCount int; LastPlayedAt time.Time}`。
- `TopPlayedTracks(limit int) ([]PlayStatEntry, error)`：`track_stats ts INNER JOIN tracks t ON t.id = ts.track_id WHERE ts.play_count > 0 ORDER BY ts.play_count DESC, ts.last_played_at DESC, t.id ASC LIMIT ?`；limit <= 0 取 50。列顺序与 `RecentTrackEntries` 一致（id, path, title, artist, album_artist, album, year, track_number, genre, comment, duration_ms, cover_path, format）+ `ts.play_count, ts.last_played_at`。
- `ClearPlayStats() error`：`DELETE FROM track_stats`。

## TUI 状态与流

- `overlayTopPlayed` / `overlayTopPlayedSearch` 枚举。
- `TopPlayedState{entries []store.PlayStatEntry; cursor int; loaded bool; tFiltered []int; tQuery string}` 内嵌到 App。
- `topPlayedLoadedMsg{entries []store.PlayStatEntry; err error}`；`cmdLoadTopPlayed` 调 `st.TopPlayedTracks(0)`。
- 打开（`library.top_played` → `6` 全局）：`activeOvl = overlayTopPlayed`、恢复 `tQuery` 到共享输入、`refreshTopPlayedFilter()`、夹紧光标、返回 `cmdLoadTopPlayed()`。
- `topPlayedLoadedMsg`：`entries` 替换后 `refreshTopPlayedFilter()`、夹紧光标；`loaded=true`。
- 过滤：`topPlayedViewLen/topPlayedIndexOf/topPlayedAt/topPlayedFilterVisible/applyTopPlayedFilter/refreshTopPlayedFilter/clearTopPlayedFilter/clampTopPlayedCursor`；`topPlayedMatches(realIdx, raw)` 使用 `matchTrackQuery(entry.Track, raw)`；过滤 chip/空态同最近播放。
- 动作（scope `overlay.top_played`）：`top_played.play_selected`（`Enter`，播放真实曲目并关闭浮层，过滤与记录保留）、`top_played.clear`（`C`，清空统计并显示 `stats_cleared` 提示，浮层保持打开并显示空态；清空同时清除过滤）、`top_played.close`（`Esc`，过滤可见时先用条件 `library.clear_filter` 清除）、`queue.append`/`queue.insert_next`（`e`/`E`）、`library.like`（`L`）、`library.search`（`/`）、导航动作（j/k/g/G/PgDn/PgUp）。
- 空态文案 `top_played_empty`（"No play stats yet" / "暂无播放统计"）；标题 `top_played_title`（"Most played" / "最常播放"），图标 `iconHistory()`。
- 渲染每行：序号 + 标题 · 艺术家 + 左侧? 右侧列显示 `N×` 计数与相对最近播放时间（复用 `formatRelativePlayedAt`），宽度不足时先丢弃时间列再丢弃次数列；Ascii 输出纯文本。

## 键位

- `library.top_played` → `6`（global，hint `hint_top_played` "Top" / "最常"，desc `action_top_played` "Most played" / "最常播放"）。
- 其余动作仅绑定 `scopeOverlayTopPlayed`；`open`? 复用 `actionReplayOpen` 风格的命名：新增 `top_played.close`、`top_played.play_selected`、`top_played.clear`。
- README 生成表新增「最常播放 / Top played」分区；帮助分区中 `top_played` 作为 current-context 不列入（与队列/最近浮层一致，仅 README 列出）。footer 槽位：`{top_played.play_selected, queue.append, library.like, top_played.clear, top_played.close}`；空统计时仅保留 close。
