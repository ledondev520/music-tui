# Proposal: recent-playlist-cli

## Why

命令行已有 `--export-playlist` 与 `--import-playlist`，但「列出歌单」这类只读查询仍需启动 TUI 按 Tab 查看；在脚本中枚举歌单或确认歌单是否存在只能读数据库。成熟播放器 CLIs 普遍提供只读列表命令。

## What Changes

- 新增 `--list-playlists`：打开数据库后按显示顺序（收藏在前，其后手动顺序）向标准输出打印每个歌单的一行摘要 `名称<TAB>曲目数`，退出 0；空歌单列表仍成功（退出 0，无输出）。该模式 SHALL NOT 启动 TUI、初始化音频或加载会话；帮助输出列出该选项。
- `--export-playlist` / `--import-playlist` 的文档与行为保持不变；`--list-playlists` 与它们同时出现时按参数错误退出非 0。
- 规格：`cli-launcher` 新增「歌单列表命令行」需求。

### Non-Goals

- 不改变既有命令行模式输出格式；不新增写操作。

## Capabilities

- `cli-launcher`

## Impact

- `cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、README 命令行用法与 `openspec/specs/cli-launcher/spec.md`。
