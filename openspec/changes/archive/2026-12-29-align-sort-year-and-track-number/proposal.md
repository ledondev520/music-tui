## Why

内存排序 `library.SortByArtistAlbum` 与数据库查询 `AllTracks` 的排序规则在非标准年份与曲目编号上不一致：

- 年份：内存侧 `normaliseYear` 解析 `"2003-01-15"` 为 2003、非法值（`"unknown"`）视为缺失并排最后；SQL 侧直接按字符串比较 `year`，`"2003-01-15"` 与 `"2003"` 视为不同且 `"2003-01-15"` 排在 `"2003"` 之前，非法字符串排在数字年份之前（非缺失）。
- 曲目编号：内存侧 `trackNum` 对 `"3/12"` 取 3、非法值视为 0 并排最后；SQL 侧 `CAST('abc' AS INTEGER)=0` 已被 `=0` 判断排最后，但 `"03"` 与 `"3"` 在内存侧相等而 SQL 侧相等（数值相等），`" 3"` 在内存侧 trim 后为 3，SQL 侧 `CAST(' 3' AS INT)=3`，这两点一致；主要差异在年份字符串格式。
- 重新同步文件后 `scanDoneMsg` 会把 DB 返回的列表再按内存规则排序，但启动时 `NewApp.seedLibraryTracks` 同样排序，两套规则不一致导致同一批曲目在「有/无 tag 刷新」或外部工具读取数据库时顺序不同；且 `year` 为 `"2003-01-15"` 时 SQL 侧与「缺失年份排最后」语义冲突（既有迁移 v3 只处理空串）。

## What Changes

- SQL 排序表达式与内存 `normaliseYear` 对齐：取年份前 4 位转整数，非法或 0 视为缺失并排最后；索引 `idx_tracks_order` 同步重建（新增迁移 v4）。
- 曲目编号表达式 trim 空格后取 `/` 前整数，与 `trackNum` 一致。
- 新增测试覆盖 `"2003"` vs `"2003-01-15"` vs `"unknown"` vs 空年份、以及带空格曲目编号在 SQL 与内存两侧顺序一致；断言查询仍走索引无临时排序。
- 更新 `library-ingestion` 规格说明两端规则一致。

## Capabilities

- `library-ingestion`：标准曲库排序在数据库与内存两端对非标准年份/编号一致。

## Impact

- 文件：`internal/store/db.go`、`internal/store/sync_test.go`、`internal/library/sort.go`（如有必要）、`openspec/specs/library-ingestion/spec.md`（通过 delta）。
- 不受影响：正常 `"YYYY"` 年份与 `"N/M"` 编号的既有顺序；内存排序对合法输入的既有行为。
