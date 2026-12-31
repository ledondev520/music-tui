# Design
- `validSortByField` 目前只接受曲库排序字段（`artist_album`、`title`、`album`、`year`、`duration`、`format`、`added`），供 `--sort-by` 校验统一使用。歌词偏移的排序维度不同（`path` / `offset` / `id`），因此新增独立校验函数 `validLyricsOffsetSortBy(field)`，并在 `sortBySet` 分支按配对模式选择校验函数：`listLyricsOffsetsSet || listLyricsOffsetsJSONSet` 用偏移字段集，其中空字段等价 `path`；其余模式仍用 `validSortByField`。
- `runListLyricsOffsets(st, sortBy string, limit int, ...)` 与 `runListLyricsOffsetsJSON(...)`：对 `lyricsOffsetEntries(st)` 的结果先 `sortLyricsOffsetEntries`（`sort.SliceStable`，`offset` 升序、相同按路径/ID；`id` 按 TrackID；`path` 为默认规则），再 `applyLimit`。文本模式仍跳过 `Path == ""` 的孤儿键后再截断。
- 校验：`sortBySet` 配对允许集合增加 `listLyricsOffsetsSet`、`listLyricsOffsetsJSONSet`；`listLimitSet` 配对允许集合增加二者。
