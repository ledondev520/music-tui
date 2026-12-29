## Why

从 Albums / Artists 分组视图（或下钻曲目列表）按 `/` 打开搜索后，`forwardToInput` 在每次按键后都会调用 `syncSearchLibraryView(strings.TrimSpace(a.searchInput.Value()) != "")`。当用户用退格把查询删空时（搜索框仍聚焦），该调用以 `active=false` 触发视图恢复：画面在搜索输入态下突然切回分组视图（或恢复下钻），搜索输入行与输入态 footer 消失，但 `activeOvl` 仍为搜索、按键仍被搜索框消费——界面与输入态失配。搜索视图的恢复应只在搜索取消（`Esc` / `library.search_cancel`）或过滤清除时发生。

## What Changes

- 搜索输入态下不再根据查询是否为空恢复视图：`forwardToInput` 仅在查询非空时调用 `syncSearchLibraryView(true)` 记录/切换，查询为空时保持不变。
- 取消搜索（`actionSearchCancel`）与清除过滤（`clearSearchFilter` / 分组视图 `Esc`）路径继续调用 `syncSearchLibraryView(false)` 恢复视图。
- 规格 `library-browsing`「分组视图发起搜索并恢复视图」补充查询清空保持搜索态的场景。

## Capabilities

- `library-browsing`：修改「分组视图发起搜索并恢复视图」，新增「搜索输入框中清空查询仍保持搜索态」「下钻搜索中清空查询不提前恢复下钻」场景。

## Non-Goals

- 不改变 `Esc` 取消搜索、`library.clear_filter` 清除过滤后恢复视图的既有行为。
- 不改变搜索语义、结果过滤或光标规则。

## Impact

- 代码：`internal/tui/keys.go`、`internal/tui/groups.go`、`internal/tui/handlers_more_test.go`
