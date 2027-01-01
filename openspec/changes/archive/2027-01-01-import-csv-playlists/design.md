# 设计

- `internal/library/m3u.go`（或新文件 `csvlist.go`）：`ParseCSVReader(r io.Reader) ([]string, error)` 使用 `encoding/csv` 读取全部记录；若首条记录含 `path`（大小写不敏感）列则取该列，否则若首条记录是已知表头（`artist`）则取末列，否则把首条当作数据取末列。空路径跳过，去重保序。
- `ParseTrackListFile(path)`：`strings.EqualFold(filepath.Ext(path), ".csv")` 走 CSV（错误信息 `parse csv: %w`），否则 `ParseM3U(path)`；相对路径按 `filepath.Dir(path)` 解析，规则与 `ParseM3U` 相同。
- `cli_playlist.go`：`runImportPlaylist` / `runImportAllPlaylists` 改为 `library.ParseTrackListFile`；目录扫描扩展名接受 `.m3u` 与 `.csv`；`M3UImportName` 通用（按扩展名去尾）。
- `cli_queue.go`：`runImportQueue` / `runImportQueueNext` 改用 `library.ParseTrackListFile`。
- 帮助文本 `--import-playlist` / `--import-all-playlists` / `--import-queue` / `--import-queue-next` 提及 M3U 或 CSV。

## 文档职责

- 行为契约：`openspec/specs/cli-launcher/spec.md`。
- 用户文档：`README.md` 命令行表。
- 变更记录：`CHANGELOG.md`。
