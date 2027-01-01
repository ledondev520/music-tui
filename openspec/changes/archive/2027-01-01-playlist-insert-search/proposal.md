## Why

歌单按查询增删已有 `--playlist-add-search <名称> --query <q>`（追加）与 `--playlist-remove-search`，而按位置插入只有新的 `--playlist-insert <名称> --track <路径>… --to-position <n>`（按路径）。想把“查询匹配到的曲目”插到歌单指定位置（例如把“最近添加”结果插到歌单开头，或把某流派的曲目按标题顺序插到专辑段前）只能先 `--list-tracks --query ...` 取出路径再逐个 `--track` 传入。新增 `--playlist-insert-search <名称> --query <查询> --to-position <下标>`，同时支持 `--sort-by` 与 `--limit`，与 `--playlist-insert` 共用位置参数与校验规则。

## What Changes

- `cmd/music-tui/cli_args.go`：新增 `--playlist-insert-search <name>` 旗标；要求 `--query` 与 `--to-position`（非负）；与 `--playlist-insert`、`--playlist-add`、`--playlist-remove`、`--playlist-add-search`、`--playlist-remove-search` 互斥；`--query`/`--limit`/`--sort-by`/`--to-position`/`--dry-run` 允许列表加入；模式计数与冲突提示；帮助行。
- `cmd/music-tui/cli_playlist.go`：新增 `runPlaylistInsertSearch(st, name, query, sortBy string, limit, position int, dryRun bool, stdout, stderr)`：用 `matchLibraryTracks` 取匹配曲目，`sortTracksByField` + `applyLimit` 后与 `runPlaylistInsertTracks` 共用插入逻辑（提取 `insertPlaylistTrackIDs` 辅助）；跳过已在歌单曲目；输出 `Inserted <N> tracks into <歌单名> at position <下标+1>` / dry-run `Would insert ...`；未知歌单退出 1。
- `cmd/music-tui/main.go`：分派；`cmd/music-tui/main_test.go` 帮助旗标列表补 `--playlist-insert-search`。
- 文档：README 命令行表格；CHANGELOG。

## Impact

- Affected specs: cli-launcher
- Affected code: cmd/music-tui/cli_args.go, cmd/music-tui/cli_playlist.go, cmd/music-tui/main.go, cmd/music-tui/main_test.go
