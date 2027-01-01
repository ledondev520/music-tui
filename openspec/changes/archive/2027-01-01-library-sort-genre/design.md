# Design: library-sort-genre

- 在 `SortOrder` 枚举中把 `SortGenre` 追加在 `SortRecentlyAdded` 之后（不重排既有常量，`SortOrderCount` 自动加一）；`SortOrderKey`/`ParseSortOrder` 映射 `genre`；`NextSortOrder` 沿用现有逻辑自然循环。
- `makeSortKey` 增加 `genre string` 字段：`foldASCII(SanitizeDisplayText(t.Genre))`；`sortPrimaryCompare` 的 `SortGenre` 分支把空曲风排到最后（与年份/添加时间缺失排最后一致），非空按升序比较；并列时回退 `sortKeyCompare`（艺术家/专辑默认顺序）保证确定性。
- `SortTracks` 的 `keys[i]` 已由 `makeSortKey` 填充，无需额外分支；默认顺序 `SortArtistAlbum` 不受影响。
- SQLite 侧 `allTracksQuery` 的默认顺序与 `idx_tracks_order` 不变（曲风排序是内存排序，刷新后仍按默认顺序入库，`o` 键切换到曲风排序）。
- 文档：README 中 `o` 与 `--sort-by` 的说明、`sort_by` 枚举与补全候选同步；帮助浮层无键位变化，golden 不需变更。
