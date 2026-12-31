# Proposal: cli-export-all-playlists

## Why

TUI 歌单列表支持 `W` 把全部（或过滤后的）歌单批量导出为 M3U 到 `exports/` 目录（不覆盖已有文件，重名追加 `-N`），但命令行只能用 `--export-playlist <名称>` 逐个导出。脚本备份全部歌单时需要多次调用且无法选择输出目录。新增 `--export-all-playlists` 复用 TUI 批量导出语义与 `uniqueExportPath` 命名规则。

## What Changes

- 新增 `--export-all-playlists` 配合可选 `--export-dir <目录>`：把数据库中的全部歌单（Favorites 使用本地化名称，与 TUI 一致）各写出一个扩展 M3U 文件到指定目录（未指定时 `store.DataDir()/exports`），不覆盖已存在文件（冲突时追加 `-2`、`-3`…）；向标准输出打印 `Exported N playlists to <目录>` 并退出 0。数据库没有歌单时打印 `Exported 0 playlists to <目录>` 并退出 0（目录不强制创建）。
- `--export-dir` 只允许与 `--export-all-playlists` 同时使用；`--export-all-playlists` 为空白无需参数；与其他一次性模式冲突作为参数错误退出 2；写出失败时输出可读错误并退出 1。
- 规格：`cli-launcher` 新增「歌单批量导出命令行」需求；README 与 `--help` 刷新。

## Capabilities

- `cli-launcher`

## Impact

- `cmd/music-tui/main.go`：新 flag、校验、`runExportAllPlaylists`（复用 `library.SanitizeFilename`、`uniqueExportPath` 逻辑可抽出共享辅助）；`cmd/music-tui/main_test.go` 新用例；README。
