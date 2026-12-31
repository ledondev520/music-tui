# Proposal: 拆分 cmd/music-tui/main.go 为按领域的多个文件

## Why

`cmd/music-tui/main.go` 已增长到约 5370 行、160 多个顶层声明，参数解析、全部一次性 CLI 模式与入口逻辑混在一个文件里，导航与评审成本高。

## What Changes

- 纯代码移动（不改任何行为、标识符或输出）：按领域拆分为
  - `main.go`：版本、`main()`、`loadSession`
  - `cli_args.go`：`cliArgs`、`parseArgsFull`、`flagProvided`、补全脚本、默认导出路径、`resolveMusicDir`
  - `cli_common.go`：`cliTrackArtist`、`jsonTrackFormat`、`jsonTimePtr`、`formatTotalDuration`
  - `cli_library.go`：搜索/搜索 JSON/搜索导出、曲目信息、同步
  - `cli_playlist.go`：歌单新建/导入/导出/改名/删除/复制/合并/去重/排序/随机/比较/增删/列出
  - `cli_queue.go`：队列预置/导入/导出/查看/移除/清理/移动/反转/重排/排序/入队/保存
  - `cli_history.go`：历史、最常播放、scrobble、会话
  - `cli_stats.go`：统计、缺失文件、重复报告、数据库检查
  - `cli_data.go`：路径、设置、备份恢复、封面缓存
  - `cli_lyrics.go`：歌词偏移、歌词导出、在线缓存清理
- 无 spec delta（`skip_specs: true`），测试文件不变（同属 package main）。

## Impact

- `cmd/music-tui/*.go`；`ARCHITECTURE.md` 可注明 CLI 文件按领域组织。
