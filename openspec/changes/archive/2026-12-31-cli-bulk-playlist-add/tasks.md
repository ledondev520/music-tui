# Tasks
- [x] 1.1 `cmd/music-tui/main.go`：`--playlist-add-search` / `--playlist-remove-search` / `--query` 旗标、`cliArgs` 字段、校验（空名称、空查询、配对、互斥）、帮助文本（Playlists 组）、分发、`runPlaylistSearchMutation(st, name, query string, add bool, stdout, stderr) int`。
- [x] 1.2 `README.md`：命令行「歌单」表补充两行。
- [x] 2.1 `cmd/music-tui/main_test.go`：解析与互斥、按查询添加跳过重复并保持库顺序、按查询移除只移除匹配曲目、收藏不区分大小写显示 Favorites、空结果 Added/Removed 0、未知歌单退出 1；`TestHelpIsGroupedAndComplete` 补充。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
