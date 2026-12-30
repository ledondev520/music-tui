# Design

- `cliArgs` 增加 `stats bool`、`exportQueue string`。`parseArgsFull` 注册 `--stats`（Bool）、`--export-queue`（String）；`flagProvided` 判定显式提供（`--export-queue ""` 视为参数错误）。
- 统一的一次性模式互斥集合：任何两个一次性模式同时提供（export-playlist、export-out、import-playlist、import-name、list-playlists、queue、search、search-queue、stats、export-queue）都作为参数错误退出 2；现有专门的错误消息保留，新选项使用 `--stats cannot be combined with other modes` / `--export-queue cannot be combined with other modes`。
- `runStats(st, stdout, stderr) int`：`st.AllTracks()` 取总数与总时长（累加 `Duration`，输出 `H:MM:SS`，小时不补零、分秒两位）；格式统计按 `t.Format()`（空串归为 `Unknown`）计数并按键字母序拼接 `FORMAT N`（无曲目时输出 `Formats: -`）；`st.GetPlaylists()` 计数跳过 `FavoritesPlaylistID`；`st.HistoryCount()` 或读取最近历史数量——核对 store 是否有 HistoryCount：有 `HistoryCount()` 方法。错误时 `music-tui: stats: %v` 退出 1。
- `runExportQueue(st, path, stdout, stderr) int`：读取 `store.KeyQueueIDs` → `parseQueueIDs` → `st.AllTracks()` 建 ID→Track 映射（保持库顺序无关，按队列顺序输出）→ 收集存在的曲目（跳过缺失）→ `library.WriteM3U(path, tracks)` → 打印 `Exported N tracks to <path>`；空队列时 `tracks` 为空仍调用 WriteM3U 写出头行，打印 `Exported 0 tracks to ...`；`path` 为空白时视为参数错误（在 parse 阶段由 `flagProvided` + TrimSpace 校验）。
- 帮助文本新增两行。

## Verification

- `cmd/music-tui/main_test.go`: 解析/帮助/冲突/空路径错误；`runStats` 对含多格式、时长、歌单、历史记录的临时库输出断言（时长格式化含超过 1 小时）；`runExportQueue` 写 M3U 内容与顺序、跳过缺失 ID、空队列、写失败路径。
- 全套门禁。
