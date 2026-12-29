## Why

在 Albums / Artists 视图下钻进入某个专辑/艺术家的曲目列表后按 `/` 搜索，`syncSearchLibraryView(true)` 会直接清空 `a.drilldown`，取消搜索后只恢复分组视图（或停留在平铺列表），用户失去了刚才下钻的上下文。从下钻状态发起搜索并取消/清除过滤后，应回到原下钻列表。

## What Changes

- 搜索激活时若存在下钻，先暂存当前 `drilldown`；搜索取消或过滤清除时恢复该下钻并重新应用过滤，而不是仅恢复分组视图。
- 通过视图键（`library.view_tracks/albums/artists`）主动切换视图时清除暂存的下钻。
- 更新 library-browsing 规格：下钻态发起搜索取消后恢复下钻曲目列表。
- 新增测试：下钻后搜索并取消，恢复下钻过滤结果；过滤清除后恢复下钻。

## Capabilities

`library-browsing`：在「分组视图发起搜索并恢复视图」中补充下钻上下文的恢复。

## Impact

- 代码：`internal/tui/state.go`、`internal/tui/groups.go`、`internal/tui/keys.go`、`internal/tui/handlers_more_test.go`
- 不影响非下钻的分组视图搜索恢复（仍恢复原分组视图与分组光标）。
