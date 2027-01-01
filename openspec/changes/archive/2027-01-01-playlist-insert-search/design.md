## Context

`runPlaylistInsertTracks`（上轮）解析路径→ID 后按顺序调用 `store.InsertTrackAtPosition` 并跳过已存在曲目。`runPlaylistSearchMutation`（`--playlist-add-search`）用 `matchLibraryTracks(st, query)` + `sortTracksByField` + `applyLimit` 处理查询。`--to-position` 已支持 `--move-playlist`、`--move-playlist-track` 与 `--playlist-insert`。

## Decisions

1. **旗标**：`--playlist-insert-search <name>` 必填非空；必须同时给出 `--query`（非空）与 `--to-position`（非负）；与 `--playlist-insert`、`--playlist-add`、`--playlist-remove`、`--playlist-add-search`、`--playlist-remove-search` 任一同用退出 2；`--to-position` 允许列表加入该旗标；`--query`/`--limit`/`--sort-by` 校验条件加入；`modeCount` 与 `--playlist-add-search`/`--playlist-remove-search`/`--playlist-insert` 归到同一槽位避免误报。
2. **逻辑**：抽出 `insertPlaylistIDs(st, pl, ids, position, dryRun, stdout, stderr)` 与 `runPlaylistInsertTracks` 共用；查询路径先 `matchLibraryTracks`、`sortTracksByField`、`applyLimit`，再取 ID 列表交给共用逻辑。输出文案与 `--playlist-insert` 完全一致。
3. **测试**：解析接受/拒绝组合；查询插入到中间与开头、`--sort-by`/`--limit` 生效、跳过已存在、dry-run 不改歌单、未知歌单退出 1。
