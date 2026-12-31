# Proposal: 从歌单整单入队的命令行模式

## Why

TUI 在歌单列表与歌单曲目层提供 `queue.playlist_append`（`I`）与 `queue.playlist_play_next`（`H`）把整个歌单追加到队尾或下一首播放；命令行已有 `--queue <路径>`（单曲追加）与 `--save-queue-playlist`（队列存为歌单），却无法把歌单批量加入持久化队列，脚本与启动器无法预置“从某歌单开始”的队列。

## What Changes

- 新增 `--queue-from-playlist <名称> --append-to-queue`？不——保持与既有旗标风格一致：新增 `--queue-playlist <名称>`（把歌单曲目按歌单顺序追加到持久化队列末尾，跳过已在队列中的 ID）与 `--queue-playlist-next <名称>`（把歌单曲目按歌单顺序插入到队列最前（下一首播放语义的批量形式），同样跳过已在队列的 ID）。两者均对 `favorites` 不区分大小写，打印 `Queued N tracks from <歌单显示名>`（N 为新入队条数；无新增打印 N=0），退出 0，不启动 TUI、不初始化音频。
- 歌单不存在或名称为空白按既有规则退出 1 / 2；与其他一次性模式互斥退出 2；帮助（Play queue 组）与 README 更新。

## Capabilities

- `cli-launcher`: 新增从歌单入队命令行要求。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。

## Non-Goals

- 不支持歌单过滤子集入队（先用 `--playlist-diff` 等生成新歌单）。
- 不修改歌单本身。
