## Why

Albums / Artists 分组列表右侧的曲目计数列宽度硬编码为 10 列（`const rightColW = 10`）。当单个分组曲目数达到 100000（英文 `100000 tracks` 为 13 列）或本地化文案更宽时，`padLeft` 不会截断，右侧计数文本换行到下一行，破坏行对齐并把面板撑出多余行。曲目列表的格式/时长列已改为按内容宽度排版，分组列表的计数列同样需要按内容宽度排版。

## What Changes

- `renderGroupList` 的右侧计数列宽改为 `max(10, 当前分组中最宽计数文本宽度)`，并在面板过窄时压缩以保证中间列至少 4 列；中间列可用宽度与计数列宽一致，每行可见宽度仍等于面板内宽。
- 更新 library-browsing 规格：分组列表右侧计数列按内容宽度排版。

## Capabilities

`library-browsing`：新增「分组视图右侧计数列按内容宽度排版」要求。

## Impact

- 代码：`internal/tui/render_tab_groups.go`、`internal/tui/width_test.go`
- 不影响曲库浏览层级、搜索与键位。
