# 歌单列表命令行支持 --sort-by 与 --limit

## Why
`--list-playlists` / `--list-playlists-json` 始终按显示顺序（收藏在前、再按手动位置）输出全部歌单，脚本想找「曲目最多的前 5 个歌单」或「最近创建的歌单」只能靠 shell 排序，而其他只读列表（曲目、搜索、队列、历史、歌词偏移）都已接入 `--sort-by` 与 `--limit`。成熟 CLI 列表命令普遍提供按字段排序与条数截断；本轮把歌单列表纳入同一套修饰旗标。

## What Changes
- `--list-playlists` 与 `--list-playlists-json` 接受 `--limit <N>`：只输出前 N 个歌单（默认显示顺序下即收藏 + 前 N-1 个用户歌单）。
- 两者接受 `--sort-by <字段>`，字段为 `name`（名称不区分大小写升序，收藏在前）、`tracks`（曲目数降序，相同按显示顺序）、`duration`（总时长降序）与 `added`（创建时间升序，相同按显示顺序）；默认（无 `--sort-by`）保持显示顺序。
- `--sort-by` / `--limit` 校验允许这两种模式配对；未知字段或不支持的模式仍以 2 退出。

## Capabilities
- `cli-launcher`：新增「歌单列表排序截断命令行」。

## Impact
- 代码：`cmd/music-tui/cli_playlist.go`、`cli_common.go`、`cli_args.go`、`main.go` 与测试。
- 文档：`README.md`、`CHANGELOG.md`。

## Non-Goals
- 不改变 `--list-playlists` 的默认显示顺序与文本 / JSON 输出形状，不新增旗标。
