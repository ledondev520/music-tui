# Proposal: M3U 导出支持歌单按查询筛选与绝对路径选项

## Why
`--export-playlist` 目前总是导出整个歌单；而 TUI 支持“导出过滤后的歌单”（`W`，`playlist-management`「导出过滤后的歌单」），CLI 缺少等价能力：用户无法只导出歌单中匹配某查询的曲目。另外导出的 M3U 写入的路径就是曲库中的路径，但有些播放器需要所有条目为绝对路径（相对路径条目在移动设备/跨目录使用时失效）；常见 M3U 工具提供 `--absolute`/规范化可见路径的选项。

## What Changes
- `--export-playlist <名称>` 支持修饰旗标 `--query <查询>`：仅导出歌单中按共享搜索语义匹配该查询的曲目（保持歌单顺序）；`--query` 为空白或未配合 `--export-playlist` 时退出 2。与 `--playlist-add-search`/`--playlist-remove-search` 共用 `--query` 旗标（不同模式组，互斥校验按现有 `modeCount` 处理）。
- 新增修饰旗标 `--absolute`：导出 M3U（`--export-playlist`、`--search`、`--history`、`--top-played`、`--export-queue`、`--export-all-playlists`）时把每条非空路径通过 `filepath.Abs` 转为绝对路径后写入；仅影响导出文件内容，不修改数据库。单独出现或与不写出 M3U 的模式同用时退出 2。
- 摘要行增加筛选口径提示仅在 `--query` 时保持现有格式 `Exported N tracks to <路径>`（N 为筛选后的数量）。

## Capabilities
- `cli-launcher`：修改「歌单导出命令行」与「搜索导出命令行」需求，补充 `--query` 与 `--absolute` 修饰旗标行为；新增「M3U 导出路径规范化」需求。

## Impact
- `cmd/music-tui/main.go`（旗标、`cliArgs`、校验、帮助、`runExportPlaylist` / 导出写路径辅助函数）、`cmd/music-tui/main_test.go`、`README.md`、`CHANGELOG.md`。

## Non-Goals
- 不改变 `--export-out` 既有的模式配对规则。
- 不实现 M3U8 编码或 Windows 路径转换。
