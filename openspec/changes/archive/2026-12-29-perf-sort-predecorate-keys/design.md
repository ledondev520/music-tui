## Context

`SortByArtistAlbum` 注释声明比较键必须与 SQLite `allTracksQuery` / `idx_tracks_order` 的表达式一致（空字符串而非展示回退、仅 ASCII 大小写折叠）。现有比较函数每比较一次就重建所有键。

## Decisions

- 定义 `sortKey struct { artist, album, title string; year, track int }` 与 `makeSortKey(t *Track) sortKey`，完全复用现有 `sortArtistKey`、`normaliseYear`、`foldASCII`、`trackNum` 逻辑，键值不变。
- 预计算 `keys := make([]sortKey, len(tracks))` 与索引 `order := make([]int, len(tracks))`（`0..n-1`），对 `order` 使用 `sort.SliceStable` 比较 `keys[order[i]]` 与 `keys[order[j]]`（同样的 5 级比较和空值靠后规则），最后按 `order` 将原切片重新排列到临时切片并拷回。这样不修改原切片中曲目的稳定相对顺序，也不改任何键的计算。
- 备选：直接对 `keys` 排序并携带原下标——等价；或让调用方跳过排序（DB 已按同序返回）。后者属于行为/调用方改动且会被 Go 排序实现差异影响，不采用。
- 验证：现有排序测试（含 SQL 空键一致性）必须通过；新增基准 `BenchmarkSortByArtistAlbum10K`（10000 首、250 艺术家/500 专辑），以及与大 n 下随机生成的等价性测试（与旧比较逻辑对比）可选。
