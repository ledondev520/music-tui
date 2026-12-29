## Context

`idx_tracks_order`（v2）表达式必须与 `allTracksQuery` 的 `ORDER BY` 完全一致才能避免 `TEMP B-TREE`。SQLite 中 `''` 小于任何数字字符串，直接 `ORDER BY year` 会把无年份曲目排最前。

## Goals / Non-Goals

- Goals：SQL 排序与 `library.SortByArtistAlbum` 的「无年份最后」语义一致；保持索引扫描，不引入临时排序。
- Non-Goals：不改 `AllTracks` 查询列与返回字段；不改内存排序函数。

## Decisions

- `ORDER BY` 与索引表达式都改为 `CASE WHEN year = '' THEN 1 ELSE 0 END, year`。`CASE` 是确定性表达式，可用于 SQLite 表达式索引。
- 新增 migration v3：`DROP INDEX IF EXISTS idx_tracks_order; CREATE INDEX idx_tracks_order ON tracks(LOWER(...), CASE WHEN year = '' THEN 1 ELSE 0 END, year, ...)`。迁移只追加，不修改已发布的 v1/v2。
- 备选：`NULLIF(year,'') IS NULL, year` 语义等价；选 `CASE` 表达更直观、跨 SQLite 版本稳妥。

## Risks / Trade-offs

- 旧库升级时重建表达式索引需要一次全表扫描；曲库规模（万级）下毫秒级，可接受。
- 需要在 `sync_test.go` 的 v1 升级测试中同时删除 v3 marker 并验证索引重建。
