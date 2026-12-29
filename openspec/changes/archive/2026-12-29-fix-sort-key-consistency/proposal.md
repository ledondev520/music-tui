## Why

`library.SortByArtistAlbum` 与 SQLite `AllTracks` 的排序键仍有不一致：

- 内存排序对空专辑艺术家/空艺术家回退为 `"Unknown Artist"`（DisplayAlbumArtist），对空标题回退为文件名（DisplayTitle）；SQL 使用 `COALESCE(...,'')` 与 `title` 空串。无标签曲目因此会在两端排到不同位置（SQL 空串排最前，内存 `unknown artist` 排到 U 之后）。
- 内存排序使用 Go `strings.ToLower`（Unicode 感知），SQLite `LOWER()` 仅转换 ASCII；含大写非 ASCII 字母（如 `É`）的字段两端比较结果不同。

规格「标准曲库排序」要求持久化查询结果与内存排序规则一致。

## What Changes

- 新增 `library` 内部排序键函数：艺术家键为 `AlbumArtist` → `Artist` → 空串；标题键为原始 `Title`；并使用仅 ASCII 的 lower（与 SQLite `LOWER` 一致）。
- `SortByArtistAlbum` 改用上述排序键，去掉 `DisplayAlbumArtist`/`DisplayTitle` 的回退显示值以及 Unicode lower。
- 扩展 `TestAllTracksOrderMatchesInMemorySort`：加入无艺术家/无标题曲目、非 ASCII 大写字母曲目，并验证 SQL 顺序与内存顺序一致。
- 更新 `library-ingestion` 规格「标准曲库排序」，明确空艺术家/空标题按空串参与排序且大小写折叠仅限 ASCII。

## Capabilities

- `library-ingestion`：数据库查询与内存排序对空标签、缺标签与 Unicode 大小写字段产生完全一致的顺序。

## Impact

- 文件：`internal/library/sort.go`、`internal/library/library_test.go`、`internal/store/sync_test.go`。
- 不受影响：展示层 `DisplayAlbumArtist`/`DisplayTitle` 的回退文案、SQL 索引结构。
