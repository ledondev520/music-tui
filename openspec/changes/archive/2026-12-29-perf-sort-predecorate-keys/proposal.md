## Why

`library.SortByArtistAlbum` 的比较函数每次比较都调用 `sortArtistKey` / `foldASCII(Album)` / `normaliseYear` / `trackNum` / `foldASCII(Title)`，其中的 `strings.Builder`/`strconv.Atoi`/`strings.TrimSpace` 会在 O(n log n) 次比较中反复分配。10k 曲库实测排序约 40ms、27.7 万次分配，优化后约 11ms、3 万次分配；它在 `NewApp.seedLibraryTracks` 每次启动都会执行，是启动路径的主要开销。排序键仅依赖单条曲目，可在排序前预计算一次。

## What Changes

- 排序前一次性预计算每首曲目的 `(artistKey, year, albumKey, trackNum, titleKey)`，排序只比较预计算值；最后按排序后的顺序把曲目写回原切片。
- 排序顺序、稳定性和与 SQLite 排序表达式的一致性完全不变（同样的键、同样的比较规则与空值靠后规则）。

## Capabilities

无行为契约变化（纯内部性能优化），标记 `skip_specs`。

## Impact

- 代码：`internal/library/sort.go`、`internal/library/library_test.go`（或新增基准文件）
- 基准：新增 `BenchmarkSortByArtistAlbum10K`，比较修改前后耗时与分配。
