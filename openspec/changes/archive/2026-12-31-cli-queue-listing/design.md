# Design: 队列查看命令行

## 决策

- 读取方式与 `--export-queue` 相同：`st.GetSetting(KeyQueueIDs)` + `parseQueueIDs`，再以 `st.AllTracks()` 建 ID → 曲目映射；不查询不存在的表，也不修改队列或会话状态。
- 文本模式跳过缺失 ID（与 `--export-queue` 的曲目口径一致），最后一行固定 `<N> tracks`；JSON 模式保留缺失 ID 以保证脚本能核对队列原始长度与悬空引用，`missing` 让消费方区分两种条目（存在曲目显式 `false`，避免键缺失歧义）。
- 命名与现有命令对齐：`--playlist-tracks` / `--playlist-tracks-json` 对应 `--queue-tracks` / `--queue-json`；两者都加入 `modeCount` 并在冲突 `switch` 中显式报错；`--export-out` 校验只允许原有四个配合模式，与它们组合退出 2。
- 提取 `queueTrackEntries(st) (ids []string, byID map[string]library.Track, err error)` 或在两个函数中重复简单逻辑；保持单文件内小函数，不新增抽象层。

## 备选

- 复用 `--export-queue -` 输出到 stdout：M3U 不是可读列表且会改变导出命令语义，弃用。
