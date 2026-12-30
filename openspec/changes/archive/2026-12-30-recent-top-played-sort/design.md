# Design

- `RecentState` 与 `TopPlayedState` 各增加 `sortOrder` 字段（`recentSortOrder`/`topPlayedSortOrder`），枚举本地定义：`recentSortRecent`（默认）、`recentSortTitle`、`recentSortArtist`、`recentSortAlbum`、`recentSortFormat`、`recentSortYear`、`recentSortDuration`；`topPlayedSortCount`（默认）、`topPlayedSortTitle`、…；循环通过 `recentNextSortOrder`/`topPlayedNextSortOrder`。
- 排序实现：复制条目切片后用 `slices.SortStableFunc` 比较：title 用 `foldASCII(SanitizeDisplayText(DisplayTitle()))`（`library` 包未导出 `foldASCII`——在 tui 内用 `strings.ToLower` 或 `library.DisplayTitle` 后 `strings.ToLower` 简化：使用与本地曲库一致的大小写不敏感 `strings.ToLower` 即可，说明与 `library.SortTracks` 的 ASCII fold 差异仅对非 ASCII 大小写）；artist 用 `Artist` 空回退 `AlbumArtist`；album；format 用 `t.Format()` 字母序；year 用 `t.Year`（空排最后）；duration 用 `t.Duration` 升序。并列时保持原顺序（`SortStableFunc` 稳定排序）——对最近播放即保持最近顺序，对最常播放即保持次数降序。
- 排序函数直接重排 `a.recentTracks`/`a.recentTimes` 同步重排（`recentTracks` 与 `recentTimes` 平行切片——核对字段名）或排序索引映射到统一重排；最常播放重排 `a.tpEntries`。排序后 `refreshRecentFilter`/`refreshTopPlayedFilter` 重算过滤；光标跟随原选中曲目 ID（若过滤后可见定位其显示索引）。状态栏 `sort_status` + 标签（`sort_recent_label` 新增 "Recent"/"最近播放"，`sort_play_count` 新增 "Play count"/"播放次数"；其余复用 `sort_title` 等）。
- keymap：`actionReplaySort ActionID = "replay.sort"` 绑定 `o` 在 `scopeOverlayRecent`，`actionTopPlayedSort ActionID = "top_played.sort"` 绑定 `o` 在 `scopeOverlayTopPlayed`；i18n 描述 "Sort recent history"/"排序最近播放" 与 "Sort top played"/"排序最常播放"；帮助 golden 与 README 刷新。
- 浮层关闭/重新打开/刷新加载消息：默认恢复（`sortOrder` 重置为默认）？决定：打开浮层时重置为默认排序，避免用户看到非预期顺序；`topPlayedLoadedMsg`/`recentLoadedMsg` 重载时按当前 `sortOrder` 应用（若设为默认则在打开时重置）。简单起见：排序状态保留到浮层关闭，关闭时重置默认。

## Verification

- 新增 `internal/tui/recent_top_played_sort_test.go`: 最近播放标题/艺术家/时长排序与并列稳定；光标跟随选中曲目；过滤态排序；空历史无操作；最常播放各字段排序与默认次数序恢复；关闭浮层后重置；键位解析与 README 表项。
- 全套门禁。
