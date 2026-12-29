## Why

搜索结果列表与歌单「添加曲目」面板的结果列表只绑定了逐行移动（`↑/↓`），没有按视口翻页（`PgDn / Ctrl+D`、`PgUp / Ctrl+U`）。大型曲库搜索出几十上百条结果时只能逐行移动；曲目列表、分组视图、歌单列表与队列浮层都支持翻页，这两个列表也应保持一致。

## What Changes

- 在 `scopeInputSearch` 与 `scopeInputAddTracks` 绑定 `nav.page_down`（`PgDn / Ctrl+D`）与 `nav.page_up`（`PgUp / Ctrl+U`），在搜索结果与添加曲目结果中按视口高度移动光标并夹紧范围。
- 更新 library-browsing 规格：搜索结果与添加曲目面板支持翻页。
- 新增测试：搜索结果与添加曲目结果翻页移动并夹紧。

## Capabilities

`library-browsing`：扩展「列表导航效率」要求覆盖搜索与添加曲目结果列表。

## Impact

- 代码：`internal/tui/keymap.go`、`internal/tui/keys_search.go`、`internal/tui/keys_playlist.go`、`internal/tui/handlers_more_test.go`
- 不影响输入框文本编辑按键（输入作用域只有显式绑定键被拦截，其余按键仍送入输入框）。
