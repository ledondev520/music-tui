## Why

队列命令已支持加到队尾（`--queue`）、加到队头（`--queue-next`）、把已有条目移动到指定下标（`--queue-move --to-index`），但无法把新曲目直接插入到队列中指定位置——例如“插到正在播放之后”或“放到队列第 3 位”。成熟播放器（mpd `addid` + `moveid`、cmus、clementine）普遍支持插入到指定位置。新增 `--queue-insert <路径>…` 配合 `--to-index <n>`：把库中曲目插入队列指定 0 起始下标（越界收敛到末尾；排队中已存在的 ID 跳过），可重复。

## What Changes

- `cmd/music-tui/cli_args.go`：新增可重复 `--queue-insert <path>` 旗标（`stringListFlag`），`--to-index` 允许与 `--queue-insert` 同用（与 `--queue-move` 互斥）；空路径校验、`--dry-run` 允许、`modeCount`/冲突提示、帮助行。
- `cmd/music-tui/cli_queue.go`：新增 `runQueueInsertAt(st, paths, index, dryRun, stdout, stderr) int`：校验路径均为受支持音频且曲库可解析（`resolveCLITrackIDs`），跳过已在队列中的 ID，在 `index`（夹紧 `[0, len]`）处按参数顺序插入；打印 `Inserted <N> tracks into the queue at position <index+1>`；`--dry-run` 打印 `Would insert <N> tracks into the queue at position <index+1>`。
- `cmd/music-tui/main.go`：分派 `len(cli.queueInsert) > 0`；`cmd/music-tui/main_test.go` 帮助旗标列表补 `--queue-insert`。
- 文档：README 命令行表格；CHANGELOG。

## Impact

- Affected specs: cli-launcher
- Affected code: cmd/music-tui/cli_args.go, cmd/music-tui/cli_queue.go, cmd/music-tui/main.go, cmd/music-tui/main_test.go
