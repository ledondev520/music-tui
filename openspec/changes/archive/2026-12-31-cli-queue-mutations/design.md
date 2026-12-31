# Design: 队列增删清空命令行扩展

## 决策

- `--queue-remove` 接受可重复的路径参数（`stringListFlag`），通过 `st.AllTracks()` 建立 path → ID 映射（清理后比较）；匹配的 ID 集合作为移除集合，一次过滤队列数组（同时去掉重复出现的同一 ID），再用 `json.Marshal` 写回 `KeyQueueIDs`。N 为实际移除的队列条目数（可能大于匹配曲目数当队列含重复 ID 时）。
- `--queue-prune` 只保留仍在曲库中的 ID（保持原顺序与重复项），N 为被移除的悬空条目数。
- 共用辅助 `loadQueueForEdit(st) (ids []string, byPath, byID, error)` 与 `saveQueueIDs(st, ids)`，避免重复 `GetSetting`/`Marshal`/`SetSetting`。保存空队列时写 `"[]"` 而不是 `null`（`make([]string,0)` 经 Marshal 为 `[]`）。
- 旗标命名：`--queue-remove <path>` 可重复（与 `--queue <path>`、`--track <path>` 同风格），`--queue-prune` 布尔。

## 备选

- 用 `--queue-remove-at <index>` 按位置移除：位置会随每次移除变化，脚本易错，弃用。
- 把 prune 合并进 `--sync`：`--sync` 已有清理逻辑但不触碰队列设置，单独命令更可预测。
