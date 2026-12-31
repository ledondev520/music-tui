# 队列与歌单整单操作支持 --dry-run 与 --query

## Why
`--queue-playlist` / `--queue-playlist-next` 已能整单入队并支持 `--dry-run`，但两个语义缺口：歌单曲目入队无法按查询筛选（想「把 Road 里所有 2000 年后的曲目追加到队尾」只能先把歌单过滤导出再导入）；`--export-queue` 无法按查询导出。另外 `--copy-playlist` / `--merge-playlist` 等整单操作已支持 `--dry-run`，但 `--queue-playlist` 系列在已排队曲目全部重复时的干跑计数与真实执行一致，而 `--queue-remove` / `--queue-next` 等已覆盖；本轮补齐 `--queue-playlist[-next]` 的 `--query` 过滤，使队列写入统一支持查询筛选。

## What Changes
- `--queue-playlist <名称>` 与 `--queue-playlist-next <名称>` 接受 `--query <查询>`：仅把歌单中按共享查询语义匹配的曲目（保持歌单顺序）追加到队尾 / 插入队头，跳过已排队 ID；`--dry-run` 仍打印 `Would queue N tracks from <名称>`（N 为实际会新增的条数）；未知歌单退出 1。
- `--export-queue <路径>` 接受 `--query <查询>`：只导出队列中仍在曲库且匹配查询的曲目（可与 `--sort-by` / `--limit` / `--absolute` 组合），摘要为实际写出条数。
- `--query` 校验允许 `--queue-playlist`、`--queue-playlist-next` 与 `--export-queue` 配对；空白查询或不支持的配对仍以 2 退出。

## Capabilities
- `cli-launcher`：新增「整单入队与队列导出查询命令行」。

## Impact
- 代码：`cmd/music-tui/cli_queue.go`、`cli_args.go`、`main.go` 与测试。
- 文档：`README.md`、`CHANGELOG.md`。

## Non-Goals
- 不改变 `--queue-playlist` 的默认顺序与去重语义，不新增旗标。
