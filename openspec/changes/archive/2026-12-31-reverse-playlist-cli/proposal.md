# 歌单反转命令行

## Why
TUI 歌单曲目层级已支持 `V` 反转（`playlist.reverse`），队列也有 `--queue-reverse` 命令行；歌单缺少对称的 `--reverse-playlist <名称>`，自动化脚本无法在无交互环境反转歌单顺序。

## What Changes
- 命令行新增 `--reverse-playlist <名称>`：按名称查找歌单（`favorites` 不区分大小写对应内置收藏），反转该书单中仍在曲库的曲目顺序并连续持久化位置，打印 `Reversed N tracks in <名称>`（N 为反转前曲库内曲目数，0/1 首仍打印摘要且顺序不变）；支持 `--dry-run`，只打印 `Would reverse N tracks in <名称>` 不改动顺序；歌单不存在以 1 退出并输出可读错误；空白名称或与其他一次性模式同用以 2 退出。
- 存储层新增 `Store.ReversePlaylist(playlistID)`，与 TUI 的 `playlist.reverse` 语义一致（`ReorderPlaylist` 反转曲库内曲目序列）。
- 帮助、README、CHANGELOG、`--dry-run` 校验与测试同步；`--dry-run` 允许列表加入 `--reverse-playlist`。

## Capabilities
- `cli-launcher`：新增歌单反转一次性模式要求。

## Impact
- 代码：`internal/store/playlist.go`、`cmd/music-tui/cli_args.go`、`cli_playlist.go`、`main.go` 与测试。
- 文档：`README.md`、`CHANGELOG.md`。

## Non-Goals
- 不新增 TUI 键位（`playlist.reverse` 已存在）。
