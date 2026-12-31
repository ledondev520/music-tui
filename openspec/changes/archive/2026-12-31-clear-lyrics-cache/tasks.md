# Tasks

## 1. 实现

- [x] 1.1 `internal/lyrics/cache.go`：`ClearCache() (int, error)` 及单测（计数 `*.json`、清理 `.cache-*.tmp`、缺失目录返回 0、错误传播）。
- [x] 1.2 `cmd/music-tui/main.go`：`--clear-lyrics-cache` 旗标、模式计数、冲突分支、`runClearLyricsCache`、帮助文本（Settings & data 组）、`cliArgs` 字段与分发。
- [x] 1.3 `README.md`：歌词小节与功能行补充说明。

## 2. 验证

- [x] 2.1 `cmd/music-tui/main_test.go`：参数解析、帮助、互斥、空缓存与有缓存时的输出与文件删除、临时文件清理。
- [x] 2.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
