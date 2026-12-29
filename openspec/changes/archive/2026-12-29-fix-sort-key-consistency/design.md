## Context

SQL 排序表达式（migration v4）为：
`LOWER(COALESCE(NULLIF(album_artist,''), artist, ''))`、year、`LOWER(album)`、track、`LOWER(title)`。
Go 内存排序当前用 Display* fallback 与 strings.ToLower。

## Decisions

- 在 `internal/library/sort.go` 增加：
  - `foldASCII(s string) string`：仅将 `A`-`Z` 转小写，与 SQLite `LOWER()` 行为一致。
  - `sortArtistKey(t *Track) string`：`AlbumArtist` → `Artist` → `""`，再 `foldASCII`。
  - 标题排序键使用 `foldASCII(t.Title)`，专辑 `foldASCII(t.Album)`。
- 无标签曲目在两端均按空串排序（位于非空值之前），与 SQL 索引表达式完全一致，无需修改迁移或索引。
- 备选：改写 SQL 表达式模拟 Go lower/文件名回退——SQLite 无 Unicode lower/basename 内置函数，且无法用索引表达；否决。

## Risks / Trade-offs

- 无标签曲目在列表中的顺序略微变化（空艺术家/空标题现在排在最前，与 DB 加载顺序一致）。
