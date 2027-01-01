## Context

`runQueueMove` 已有 `--to-index` 校验（`queueMoveSet != toIndexSet` 报错，`*toIndex < 0` 报错）。`resolveCLITrackIDs` 校验音频扩展名与曲库存在；`freshQueueIDs` 计算未被队列包含的 ID；`saveQueueIDs` 持久化 JSON 数组；`prependQueueIDs` 把新 ID 插到队头。

## Decisions

1. **旗标组合**：`--queue-insert`（可重复）必须与 `--to-index` 同时给出；`--queue-move` 与 `--queue-insert` 不可同时给出（退出 2）；`--to-index` 仅允许与 `--queue-move` 或 `--queue-insert` 共用（更新原来的 `queueMoveSet != toIndexSet` 校验）。空路径与非音频/不在曲库的路径报错退出 1（与 `runQueueNext` 一致）。
2. **语义**：目标下标是插入后第一个新曲目在队列中的 0 起始位置，夹紧到 `[0, len(existing)]`。已在队列中的曲目跳过（不移动）；全部已入队时打印 `Inserted 0 tracks into the queue at position <index+1>` 且不写库。插入顺序保持参数顺序。队列里已失效的 ID 保留原位，计入位置。
3. **输出**：`Inserted <N> tracks into the queue at position <pos>`（1 起始展示为 `position <index+1>`，与 `runQueueMove` 的 `Moved X to position N` 风格一致）；dry-run 前缀 `Would insert`。
4. **帮助**：在 `--queue-next` 行附近新增 `    --queue-insert <path>          insert an audio file at --to-index in the saved queue (repeatable)`。
