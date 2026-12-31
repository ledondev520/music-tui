# Proposal: cli-sync-rescan

## Why

命令行已覆盖歌单、队列、搜索、统计，但没有「同步曲库」入口：`sync` 只在 TUI 启动时或 `Ctrl+R` 触发。脚本/定时任务（cron 定期刷新曲库、新曲目入库后直接 `--search` 或 `--stats`）需要一次性执行与 TUI 启动相同的增量同步并报告结果。成熟工具（beets 的 `import`、mpd 的 `update --wait`）都提供无界面同步命令。

## What Changes

- 新增 `--sync` 一次性模式：打开数据库、读取已配置的音乐目录（`store.KeyMusicDir`，位置参数可覆盖本次目录但不写回？——设计：若提供位置参数则作为本次同步目录且不持久化；未提供时使用已保存的音乐目录，缺失时回退 `resolveMusicDir("")` 并保存），执行与 TUI 启动相同的增量曲库同步（复用 `store` 同步逻辑与 `library` 扫描流程，核对启动同步实现），完成后向标准输出打印 `Synced N tracks (A added, R removed)` 并退出 0；同步失败向标准错误输出可读错误并退出 1。
- 该模式与所有其他一次性模式互斥，并为 `--stats`/`--search` 前的常见动作；帮助输出列出该选项；不启动 TUI、不初始化音频。

## Capabilities

- `cli-launcher`

## Impact

- `cmd/music-tui/main.go`（flag、校验、`runSync`）、`cmd/music-tui/main_test.go`、`README.md`；核对 `internal/library` 扫描与 `internal/store` 同步（`PruneMissing`/`UpsertTrack`）在 `cmd` 可直接复用还是需要移动少量逻辑到 `library`/`store`。
