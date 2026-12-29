## Context

`renderGroupList(innerW, innerH)` 在 `activeGroups()` 之后计算 `rightColW` 时遍历所有分组：

```go
rightColW := 10
for _, g := range groups {
    if w := strWidth(fmt.Sprintf(T("library_count"), len(g.IDs))); w > rightColW {
        rightColW = w
    }
}
```

分组数量随曲库规模增长（10k 曲库可有 10k 专辑），而每帧只渲染 `maxRows` 行。分组与格式偏好、曲目集合绑定，在 `rebuildGroups` 中一次算出最大曲目数即可。

## Decisions

- `LibraryState` 新增 `albumGroupMaxN`、`artistGroupMaxN`，`rebuildGroups` 调用 `buildTrackGroups` 后用同一趟结果记录最大值（`maxGroupTrackCount(groups)`），两者总是一致。
- 新增无分配辅助 `countTextWidth(tmpl string, n int) (int, bool)`：仅当 `tmpl` 恰含一个 `%d` 时返回 `strWidth(prefix) + digitsWidth(n) + strWidth(suffix)`；否则返回 `false`，调用方回退旧循环。`digitsWidth(0)` 为 1，负数为 1（不会出现但保持安全）。
- `renderGroupList` 读取 `a.albumGroupMaxN` / `a.artistGroupMaxN`（按当前视图），若分组缓存尚未构建（`activeGroups` 已保证构建）也可安全使用 0 → 位数 1，宽度不低于 10。实际上 `activeGroups` 总会在读取前完成重建。
- 行为保持：`T("library_count")` 在 EN 为 `"%d tracks"`、ZH 为 `"%d 首"`，两语言宽度均与 `strWidth(fmt.Sprintf(...))` 完全一致；新增测试覆盖两种语言与 0/1/9/10/99/100/999/1000/100000 等计数边界。
- 备选：缓存 `rightColW` 并在语言切换时刷新（`refreshLocalizedUI`）。采用算术计算更简单，跨语言无需失效逻辑，且每帧只做常数次 `strWidth`。
- 基准：新增 `BenchmarkRenderGroupList10K`（10000 个专辑分组、120×40 终端），比较修改前后 `-benchmem`；期望分配次数从 ~10000 降至与可见行数同量级。
