## Why

在搜索结果中用 `Enter`（`library.search_play`）播放某一行后，`handleSearchAction` 会清空 `lastQuery`。随后若在设置面板切换格式偏好，`applyFilter()` 因 `raw != a.lastQuery` 误判为「新搜索」并把光标重置到首项 `0`，用户选中的结果行丢失；同理，在搜索结果内切换格式偏好时 `lastQuery` 也未同步，导致光标跳回首项。

## What Changes

- `library.search_play` 关闭搜索框时不再清空 `lastQuery`（改由下次搜索输入时基于实际查询变化重置光标），保持 `lastQuery` 与实际过滤条件一致。
- `applyFilter()` 在无新查询变化时不重置光标到首项（沿用现有 `queryChanged` 判断）；格式偏好切换后光标保持在原位置或按越界夹紧。
- 更新 library-browsing 规格：搜索结果播放/切换格式后保留光标位置。
- 新增测试：搜索选中第 2 行播放后切换格式偏好，光标不被重置到首项（若仍有效）。

## Capabilities

`library-browsing`：补充搜索过滤后光标保持语义。

## Impact

- 代码：`internal/tui/keys_search.go`、`internal/tui/handlers_more_test.go`
- 不改变输入新查询时跳回首项的行为（`applyFilter` 中 `queryChanged && raw != ""` 分支保留）。
