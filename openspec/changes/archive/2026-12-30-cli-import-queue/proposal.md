# Proposal: cli-import-queue

## Why

命令行可用 `--queue <路径>`（可重复）把单首曲目加入持久化播放队列，也可用 `--export-queue <路径>` 导出队列 M3U，但反向恢复「从 M3U 文件把整份曲目列表加入队列」需要逐条 `--queue` 或导入成歌单再在 TUI 里入队。脚本与跨设备场景需要一条命令从 M3U（含 `--export-queue` 产出的文件）恢复队列。

## What Changes

- 新增 `--import-queue <m3u 路径>` 一次性模式：解析 M3U（复用 `library.ParseM3U`，相对路径按 M3U 所在目录解析、重复路径去重），按曲库中清理后的路径匹配曲目，把匹配到的曲目 ID 按 M3U 顺序追加到持久化播放队列末尾（已在队列的跳过），打印 `Queued N tracks` 并退出 0；未匹配任何曲库曲目时仍退出 0 且打印 `Queued 0 tracks`；文件不存在或解析失败向标准错误输出可读错误并退出非 0 且不修改队列。
- 该选项与其它一次性模式（export/import/list/queue/search/stats/export-queue/rename/delete）互斥，空白路径为参数错误退出 2；帮助文本与 README 更新。
- 规格：`cli-launcher` 新增「队列导入命令行」需求。

## Capabilities

- `cli-launcher`

## Impact

- `cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。
