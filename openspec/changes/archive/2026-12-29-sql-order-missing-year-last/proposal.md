## Why

OpenSpec `library-ingestion` 的「标准曲库排序」要求：年份缺失的曲目排在有年份曲目之后；`library.SortByArtistAlbum` 满足该规则，但 `store.AllTracks` 使用的 SQL `ORDER BY year` 把空字符串 `''` 排在 `1999`/`2000` 之前。实际复现：同一 artist/album 下 `Year=""` 的曲目排在了 `Year="2000"` 前面，从数据库加载（启动/重扫）后的列表顺序违背规格，与内存排序结果不一致。

## What Changes

- `allTracksQuery`（及 `idx_tracks_order` 表达式索引，通过新增迁移 v3）的年份排序键改为 `CASE WHEN year = '' THEN 1 ELSE 0 END, year`，使缺失年份排最后且保持索引扫描无临时排序；同时缺失/无法解析的曲目编号（解析值为 0）排在有编号曲目之后，与 `library.SortByArtistAlbum` 一致。
- 调整 `Store.AllTracks` 排序测试，新增缺失年份排最后、`TRCK "2/12"` 数字排序的回归断言。
- 更新 `TestMigrationUpgradeFromV1` 覆盖 v3 索引重建。

## Capabilities

- `library-ingestion`：细化为数据库查询与内存排序行为一致，缺失年份排最后。

## Impact

- 文件：`internal/store/db.go`（query + migration v3）、`internal/store/sync_test.go`。
- 不受影响：TUI 分组视图（`buildTrackGroups` 依赖 `AllTracks` 顺序，修正后与规格一致）、playlist 顺序。
