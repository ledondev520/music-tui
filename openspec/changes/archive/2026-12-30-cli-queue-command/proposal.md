# Proposal: cli-queue-command

## Why

命令行已有歌单导出/导入与 `--list-playlists`，但无法在启动 TUI 之前把曲目放进持久化播放队列（例如脚本或桌面启动器预先排好下次收听队列）。持久化键 `queue_ids` 与队列恢复逻辑已存在，只缺一个非交互入口。

## What Changes

- 新增 `--queue <路径>`（可重复）：在打开数据库后，把给定音频文件路径在曲库中匹配到的曲目 ID 追加到 `queue_ids` 末尾（已存在的 ID 跳过，重复参数去重），不启动 TUI、不初始化音频；全部参数均与曲库匹配时向标准输出打印加入数量摘要并退出 0；有任一参数不在曲库或不是受支持的音频路径时向标准错误输出可读错误并退出非 0 且不修改队列。
- 与 `--export-playlist`/`--import-playlist`/`--list-playlists` 同时出现时按参数错误退出非 0；帮助输出列出该选项。

### Non-Goals

- 不启动 TUI、不修改 `last_track_id`/会话字段，不新增参数到无关模式。

## Capabilities

- `cli-launcher`

## Impact

- `cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、README 命令行说明。
