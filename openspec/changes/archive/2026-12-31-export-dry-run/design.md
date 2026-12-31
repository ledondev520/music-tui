# Design
- 校验：`--dry-run` 允许条件追加 `exportPlaylistSet || exportQueueSet || exportAllSet || (searchProvided && exportOut != "") || (listTracksSet && exportOut != "") || (historySet && exportOut != "") || (topPlayedSet && exportOut != "")`。
- 各导出函数增加 `dryRun bool` 参数：
  - `runExportPlaylist(st, name, outPath, query, sortBy string, limit int, absolute, dryRun bool, ...)`：解决 `outPath`（空则默认路径）后若 `dryRun` 打印 `Would export %d tracks to %s\n` 并返回 0，不调用 `writeM3U`。
  - `runSearchExport(st, query, path, absolute bool, sortBy string, limit int, dryRun bool, ...)` 同理。
  - `runListTracks(st, outPath, absolute, query, sortBy, limit, dryRun, ...)` 同理。
  - `runHistory` / `runTopPlayed(..., dryRun bool, ...)`：`outPath != ""` 分支中干跑打印并返回。
  - `runExportQueue(st, path, query, absolute, sortBy, limit, dryRun, ...)` 同理。
  - `runExportAllPlaylists(st, dir, query, sortBy, limit, absolute, dryRun, ...)`：解析 `dir` 后统计将导出的歌单数（仍加载各歌单验证错误），干跑打印 `Would export %d playlists to %s\n`。
- `main.go` 分派传入 `cli.dryRun`；测试 call sites 追加 `false`，新增干跑测试。
