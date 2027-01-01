# Design: remove-play-log-by-path

- `store.RemovePlayLogTrack`: `DELETE FROM play_log WHERE track_id = ?`，用 `RowsAffected` 返回删除行数；空 `trackID` 返回 `0, nil`，与 `RemovePlayHistory`/`RemovePlayStats` 约定一致。
- `runRemovePlayLog(st, paths, dryRun, stdout, stderr)` 与 `runRemoveStats` 结构一致：加载曲库建立 `filepath.Clean(path) → id` 映射，对每个去重后的路径查询 `PlayLogRows()` 计数或调用删除；N 为日志行数（不是曲目数）。
  - 实现上先一次性读取 `PlayLogRows()` 构建 `id → count`，再按去重路径累加命中行数；`dry-run` 仅打印，否则逐 id 调用 `RemovePlayLogTrack`。
- 新旗标 `--remove-play-log` 使用 `stringListFlag`（与 `--remove-history`/`--remove-stats` 相同），校验分支与它们并列；在 `main.go` 的 removed-history/removed-stats 分支旁分派。
- 备选方案：在 TUI 收听统计浮层新增 `x` 逐曲目移除——涉及 undo 与排序重建，粒度较大，本轮先落地 CLI 与 store 层，后续可复用同一 store 方法。
