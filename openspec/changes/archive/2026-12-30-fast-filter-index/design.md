# Design

- `filteredIdxs` 在未过滤且格式偏好为“全部”且无下钻时直接复用 `identityIdxs`（`applyFilter` 已有该分支）。`rebuildFilteredPos` 检测 `filteredIdxs[i] == i` 的恒等序列：置 `posByIdentity = true`、`posByID = nil`，`filteredPos` 走 `trackPos(id)`（`trackPosByID` 缓存已存在）。下钻/搜索/格式偏好过滤时仍构建 `posByID`，但复用容量足够的旧 map 并 `clear()` 后重填，消除每帧的 map 桶分配。
- 注意 `trackPosByID` 与 `tracks` 顺序一一对应；恒等过滤列表下位置相等，语义与旧 `posByID` 完全一致。过滤后 `filteredIdxs` 非恒等 → 仍走 map。
- 现有测试 `TestFilteredPosUsesCache` 断言 `len(a.posByID) == len(tracks)`：恒等情况下改为断言 `len(a.trackPosByID) == len(tracks)` 且 `filteredPos` 结果正确。
- `containsFoldPre`：对 ASCII 字段与 ASCII 查询（小写 q），首字符在字符串中可能为大写或小写两种字节，`strings.IndexByte`（汇编 SIMD）分别查找两种形式并取较早命中，命中后用原逐字节比较验证余下 n-1 个字符（区分大小写折叠）。未命中任一形式即不可能匹配（因为折叠后首字符必为小写），返回 false。非 ASCII 字段或查询保持原路径。

## 验证

- `TestContainsFoldPreMatchesLegacy`（表驱动覆盖空串、大小写、非 ASCII、前缀/后缀、首字节大写）与 `TestFilteredIdentityFastPath`（恒等与非恒等过滤的位置映射）。
- 基准：`BenchmarkApplyFilter10K/Empty` 与 `BenchmarkSelectTrackIndices10K/Title|Prefix` 的 ns/op、B/op、allocs/op 对比。
