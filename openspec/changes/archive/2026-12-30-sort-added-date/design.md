# Design

- `Track.AddedAt time.Time` 由查询扫描 `added_at`（Unix 秒；<=0 视为零值=未知）。`sortKey` 新增 `addedAt int64`（Unix 纳秒或秒）；`SortRecentlyAdded` 比较 `addedAt` 降序，相等或缺失时回退 `sortKeyCompare`（默认艺术家/专辑序）。
- `SortOrderCount` 追加在末尾（`SortRecentlyAdded` 位于 `SortFormat` 之后），旧持久化键（`artist_album`/`title`/…）解析不变；`SortOrderKey` 返回 `"added"`，`ParseSortOrder` 识别 `"added"`。
- SQL 的 `added_at` 会因切换排序而改变，为保持查询计划测试（索引匹配）与既有排序一致性，新排序仅在内存中排序，`allTracksQuery` 的 ORDER BY 保持默认艺术家/专辑序不变。
- 本地 `o` 循环由 `library.NextSortOrder` 驱动，自动包含新排序；`sortOrderLabel` 增加本地化标签 `sort_recently_added`。

## 验证

- `internal/library/sort_order_test.go`：按添加时间排序（新在前、缺失在后、并列回退）与键往返。
- `internal/store/db_test`/`sync_test`：`AllTracks` 与 `GetPlaylistTracks` 读取 `AddedAt`。
- `internal/tui/sort_order_test.go`：`o` 循环到最近添加并持久化。
- `go test ./...`、race、golangci-lint。
