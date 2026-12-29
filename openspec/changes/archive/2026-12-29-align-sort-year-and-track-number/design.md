## Context

`library.SortByArtistAlbum` 使用 `normaliseYear`（取前 4 位、`Atoi`、失败为 0 → 排最后）与 `trackNum`（trim、取 `/` 前、`Atoi`、失败为 0 → 排最后）。SQL 迁移 v3 只把 `year = ''` 与 `CAST(...)=0` 判为缺失，对 `"2003-01-15"`、`"abc"`、`" 3"` 等输入与内存规则不同。SQLite 对 `year` 字符串比较为字典序，`"2003-01-15" < "2003"` 违背同一年份语义。

## Goals / Non-Goals

- Goals：两条排序路径对同一批曲目输出相同顺序；查询仍命中 `idx_tracks_order` 且无 `TEMP B-TREE`。
- Non-Goals：不改变公开排序字段顺序；不改 `Track` 字段或写入格式。

## Decisions

- SQL 表达式：年份 `CASE WHEN CAST(SUBSTR(TRIM(year),1,4) AS INTEGER) = 0 THEN 1 ELSE 0 END, CAST(SUBSTR(TRIM(year),1,4) AS INTEGER)`；曲目编号 `CASE WHEN CAST(SUBSTR(TRIM(track_number),1,INSTR(TRIM(track_number)||'/', '/')-1) AS INTEGER) = 0 THEN 1 ELSE 0 END, CAST(...)`。
- 新增迁移 v4：`DROP INDEX IF EXISTS idx_tracks_order; CREATE INDEX idx_tracks_order ON tracks(<same expressions>)`；迁移 v3 不修改（append-only 规则）。
- `allTracksQuery` 的 ORDER BY 同步替换为相同表达式。
- 备选：在 Go 侧对 `AllTracks` 结果再排序——破坏数据库作为排序真相且多一次排序开销，否决。

## Risks / Trade-offs

- 旧库升级时重建一次索引；曲目量大时耗时秒级，可接受。
- SQLite `CAST('2003-01' AS INTEGER)` 按前导数字解析为 2003，与 Go 取前 4 位再 `Atoi` 对 `"2003-01-15"` 一致；对 `"03"` 两侧均为 3；对 `"002003"` Go 取 `"0020"`→20 而 SQL 得 2003，属极端异常输入，规格不承诺。
