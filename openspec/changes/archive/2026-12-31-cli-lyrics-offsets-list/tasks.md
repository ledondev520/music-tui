# Tasks

## 1. Store 层

- [x] 1.1 `internal/store/db.go`：`SettingsWithPrefix`；`settings_batch_test.go` 覆盖前缀匹配、通配符转义、空前缀报错。

## 2. CLI 层

- [x] 2.1 `cmd/music-tui/main.go`：`--list-lyrics-offsets` / `--list-lyrics-offsets-json` 旗标、模式计数、冲突分支、`runListLyricsOffsets` / `runListLyricsOffsetsJSON`、帮助文本（Settings & data 组）、`cliArgs` 字段与分发。
- [x] 2.2 `README.md`：歌词小节与功能行补充说明。

## 3. 验证

- [x] 3.1 `cmd/music-tui/main_test.go`：解析、帮助、互斥、空列表 `0 lyrics offsets` / `[]`、文本行与排序、孤立键跳过（文本）与 `path: null`（JSON）、非法偏移值按 0。
- [x] 3.2 全套门禁；CHANGELOG；归档；`openspec validate --all --strict`。
