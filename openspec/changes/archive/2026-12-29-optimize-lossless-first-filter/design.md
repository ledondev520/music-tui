# Design

- `applyFormatPreference`：`best map[string]entry` 已存 `idx`，改为 `keep := make([]bool, len(tracks))`，遍历 map 标记 `keep[e.idx] = true`，再按序输出。
- `applyFormatPreferenceIndices`：`entry.pos` 存的是位置值 `i`（是 `tracks` 下标而非 idxs 下标），同理用 `keep := make([]bool, len(tracks))` 标记 `e.pos`，再按 idxs 顺序输出（不要用 len(idxs) 在过滤后 idxs 只是子集时越界——用 len(tracks) 或 map 长度）。注意保留原实现 `for _, i := range idxs { if e := best[key]; e.pos == i }` 语义；bool slice 按 tracks 下标标记等价。
