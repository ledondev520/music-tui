# Design: 队列移动与反转命令行

## 决策

- `--queue-move` 复用 `queueTrackEntries` 的 path→ID 逻辑（需要新的 byPath 映射，直接遍历 `AllTracks()` 建立）；队列数组按 ID 匹配第一个出现位置，移除后插入到夹紧后的目标下标（以移除后的切片下标计算，目标越界夹紧到 `len-1`）。
- 成功输出含曲目标题（`DisplayTitle()`）与 1 起始位置，便于脚本确认；未找到匹配时退出 1 并给出可读错误，保持队列不变。
- `--queue-reverse` 原地交换（`slices.Reverse`）后经 `saveQueueIDs` 保存。
- 模式计数与冲突分支与 `--queue-remove` / `--queue-prune` 完全一致。

## 备选

- `--queue-move` 接受 0 起始下标输出：面向用户 1 起始更直观，JSON 侧仍可用 `--queue-json` 的下标核对，弃用 0 起始。
