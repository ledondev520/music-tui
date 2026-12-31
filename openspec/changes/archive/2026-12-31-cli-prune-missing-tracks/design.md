## Context

`Store.PruneMissing(existingPaths)` 已由同步流程使用，接受「现存路径集合」并删除不在集合中的曲目，同时清理 playlist_tracks、play_history、track_stats 与 lyrics_offset 设置项。其内部按路径比较，绕过了 `AllTracks` 的排序，直接处理 `tracks` 表。

## Goals / Non-Goals

- 复用同步剪枝语义，保证命令行与 TUI 同步结果一致。
- 试运行只读，不修改数据库。
- 不改动 TUI；不改动 `--missing-files` 输出。

## Decisions

- 新增 `runPruneMissing(st, dryRun, stdout, stderr)`：先 `AllTracks()` 构建 `existingPaths`（对每个非空路径 `os.Stat` 成功则加入集合，空路径不加入即被剪除，与同步一致），再统计将删除数：缺失数 = 曲库中 `os.Stat` 失败（含空路径）的数量；`dryRun` 时打印 `Would remove N missing tracks` 并退出 0；否则调用 `st.PruneMissing(existing)` 并按实际返回值打印 `Removed N missing tracks`。
- 与 `--missing-files` 不同：`PruneMissing` 删除的是「不在 existingPaths 中」的路径，空路径的曲目也会被删除（同步行为一致）。测试覆盖。
- 校验：`--prune-missing` 是独立一次性模式，计入 modeCount；与其他模式互斥（自动走 default conflicting modes 或显式 case）；`--dry-run` 校验列表加入 `pruneMissingSet`。
- dispatch 放在 `missingFiles` 分支附近（Library 查询之后，写库模式之前）。
