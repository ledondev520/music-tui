# Tasks
- [x] 1.1 `cmd/music-tui/main.go`：`--queue-playlist` / `--queue-playlist-next` 旗标、`cliArgs` 字段、空名称 / 互斥校验（计入 `modeCount`）、帮助文本（Play queue 组）、分发、`runQueueFromPlaylist(st, name string, front bool, stdout, stderr) int`。
- [x] 1.2 `README.md`：命令行播放队列表补充两行。
- [x] 2.1 `cmd/music-tui/main_test.go`：解析与互斥、收藏不区分大小写、空歌单、追加到队尾跳过重复、插入队头保持顺序、未知歌单退出 1；`TestHelpIsGroupedAndComplete` 补充。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
