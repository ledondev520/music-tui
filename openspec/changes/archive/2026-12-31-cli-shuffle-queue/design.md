## Context

TUI `queue.shuffle` 在 `a.ids` 上原地执行 Fisher-Yates（`for i := n-1; i > 0; i-- { j := rand.Intn(i+1); swap }`），缺失条目也参与洗牌。CLI 持久化队列为 `settings.queue_ids` 的 JSON 数组，可用 `queueTrackEntries` / `parseQueueIDs` 与 `saveQueueIDs`。

## Goals / Non-Goals

- 与 TUI 随机重排语义一致；空/单项无操作。
- 不改 TUI、不修改曲库或播放状态。

## Decisions

- `runShuffleQueue(st, dryRun, stdout, stderr) int`：读取 `KeyQueueIDs` → `parseQueueIDs`；`dryRun` 打印 `Would shuffle N queued tracks` 返回 0；否则若 `len(ids) > 1` 用 `math/rand` Fisher-Yates（`shuffleIDsWithRand(ids, rand.Intn)` 包级函数便于确定性测试）然后 `saveQueueIDs`；打印 `Shuffled N queued tracks`。N 为队列条目总数（含悬空 ID，与 TUI 提示一致）。
- `shuffleIDsWithRand` 位于 main.go 或新文件，导出到测试可通过参数替换 `rand.Intn`；测试使用恒等 `intn` 验证 no-op 与反转 `intn = func(n int) int { return 0 }`。
- 校验：`shuffleQueueSet := flagProvided(fs, "shuffle-queue")` 计入 `modeCount`，互斥 switch 增加 case，`--dry-run` 校验列表加入 `shuffleQueueSet`，`cliArgs` 增加 `shuffleQueue bool`；dispatch 放在 `queueReverse` 附近。
