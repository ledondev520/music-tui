# 歌词偏移列表支持 --sort-by 与 --limit

## Why
`--list-lyrics-offsets` 与 `--list-lyrics-offsets-json` 按路径排序输出全部歌词偏移，但无法只看「偏移量最大（最早 / 最晚）的前几首」来排查错位歌词；同时 `--limit` 与 `--sort-by` 已覆盖其余只读列表，唯独歌词偏移列表没有接入，导致 `--list-lyrics-offsets --limit 10` 被参数校验拒绝。本轮为这一对列表模式接入同一套排序 / 截断语义。

## What Changes
- `--list-lyrics-offsets` 与 `--list-lyrics-offsets-json` 接受 `--limit <N>`：只输出前 N 条（按既有路径排序，或无路径的孤儿键排在后面），文本摘要 `<N> lyrics offsets` 与 JSON 数组长度为截断后的数量。
- 两者接受 `--sort-by <字段>`，字段为 `path`（默认，路径升序、孤儿键在后）、`offset`（偏移量升序，相同则按路径）、`id`（track ID 升序）；未知字段或不支持的配对以 2 退出。
- `--sort-by` / `--limit` 参数校验允许这两种模式配对；帮助与 README 行同步更新。

## Capabilities
- `cli-launcher`：新增「歌词偏移列表排序截断命令行」。

## Impact
- 代码：`cmd/music-tui/cli_lyrics.go`、`cli_common.go`、`cli_args.go`、`main.go` 与测试。
- 文档：`README.md`、`CHANGELOG.md`。

## Non-Goals
- 不改变 `--lyrics-offset` 的写入与夹紧规则，不新增旗标，不修改缓存清理命令。
