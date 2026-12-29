## Context

`renderGroupList` 中 `const rightColW = 10`；`countStr := padLeft(fmt.Sprintf(T("library_count"), len(g.IDs)), rightColW)`。`library_count` 英文为 `%d tracks`，中文为 `%d 首`。分组数量通常远小于曲目数，在渲染时遍历当前分组计算最宽计数文本成本可忽略，无需额外缓存状态。

## Decisions

- 在 `renderGroupList` 内计算 `rightColW`：遍历 `groups` 取 `strWidth(fmt.Sprintf(T("library_count"), len(g.IDs)))` 的最大值，下限 10；上限 `innerW - leftFixW - 4`（保证中间列至少 4 列，与曲目列表 `trackRightColW` 的策略一致），结果小于 0 时取 0。
- 只修改渲染与宽度计算，不改分组构建、图标列与选中行样式。
