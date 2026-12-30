# Design

- 搜索匹配逻辑目前位于 `internal/tui/search.go`（未导出）。为避免 cmd 依赖 tui 内部细节并保持单一语义来源，新增 `internal/library/search.go`：`TokenizeSearch(raw) []SearchToken`、`MatchTrackQuery(track Track, raw string) bool`（导出）+ 现有 `tokenASCIIFlags`/`containsFoldPre` ASCII 快路径复制/迁移到此；`internal/tui/search.go` 改为薄封装调用 `library` 包（保持现有个体函数名与测试不变：`tokenizeSearch`/`trackMatchesTokens`/`matchTrackQuery` 委托给 library）。这样 CLI 与 TUI 共享完全一致的 `s:/a:/t:/f:/g:/y:`、AND、引号短语与大小写折叠语义。
- `cliArgs` 增加 `searchQuery`、`searchQueueQuery` 字段；`parseArgsFull` 注册 `--search`、`--search-queue`（字符串标志），校验：两者互斥；任一非空时不得再与 `--export-playlist`/`--export-out`/`--import-playlist`/`--import-name`/`--list-playlists`/`--queue` 同时提供（参数错误退出 2）；空白查询参数错误退出 2；帮助文本列出两行。
- `runSearchTracks(st, query, queue bool, stdout, stderr) int`：`st.AllTracks()`（已按默认排序返回）；对每首 `library.MatchTrackQuery(tr, query)` 收集；非 queue 模式：每行 `tr.Artist<TAB>tr.DisplayTitle()<TAB>tr.Path`（空艺术家用 `AlbumArtist` 回退？保持简单：`DisplayArtist()` 若存在，否则空串——查找 library.Track 现有 helper）；打印每行后输出 `Matched N tracks`? 规范：输出每行匹配曲目，最后向 stdout 打印 `Matched N tracks`（脚本可读）；0 匹配时只打印 `Matched 0 tracks` 并退出 0。queue 模式：按结果顺序追加到 `store.KeyQueueIDs` JSON 队列（跳过已在队列的 ID，与 `--queue` 相同的持久化方式，parseQueueIDs/encode 辅助复用），打印 `Queued N tracks`，退出 0；读取/保存 DB 失败向 stderr 输出可读错误退出 1。
- 输出格式字段：`artist := tr.Artist; if artist == "" { artist = tr.AlbumArtist }`, `title := tr.DisplayTitle()`（若为空回退 `filepath.Base(tr.Path)`，与 TUI 显示一致——核对 `DisplayTitle` 实现）。

## Verification

- `internal/library/search_test.go` 保留现有查询语义测试（迁移后跑通）；新增匹配边界测试（前缀、引号、多词 AND、Unicode 大小写、空查询）。
- `cmd/music-tui/main_test.go` 新增：解析与冲突、帮助列出选项、`runSearchTracks` 打印格式/排序/无匹配、`--search-queue` 追加跳过重复并持久化。
- 全套门禁。
