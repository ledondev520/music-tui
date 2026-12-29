## Why

曲目列表（Local 曲目、歌单曲目）、分组视图（Albums / Artists）与队列浮层都已支持 `PgDn / Ctrl+D` 与 `PgUp / Ctrl+U` 按可见高度翻页，但歌单列表层（Playlist tab 的 depth == list）只支持逐行与首尾跳转。歌单数量多时翻页缺失与其它列表不一致。

## What Changes

- 键位注册表把 `nav.page_down` / `nav.page_up` 加入 `scopePlaylistList`。
- `handlePlaylistListAction` 处理 `actionNavPageDown` / `actionNavPageUp`：歌单列表可见高度与 `renderPlaylistListLevel` 一致（`panelInnerH - 2` 头部行，至少有 1 行；以内联输入态不改变列表区可见行数），光标按页移动并夹紧到 `[0, len(playlists)-1]`，移动后同步 `mqPlRow`。
- 新增测试：歌单列表翻页移动、夹紧与空歌单安全，以及 PgDn/PgUp 键位解析。
- 更新 `keybinding-system`、`library-browsing` 与 `playlist-management` 规格，重新生成 README 键位表。

## Capabilities

- `library-browsing`：所有主列表视图支持一致的翻页键。
- `keybinding-system`：`nav.page_down` / `nav.page_up` 绑定覆盖 `scopePlaylistList`。
- `playlist-management`：歌单列表层的导航动作包含视口翻页。

## Impact

- 文件：`internal/tui/keymap.go`、`internal/tui/keys_playlist.go`、`internal/tui/handlers_more_test.go`（或新测试）、`README.md`（`go generate`）。
- 不受影响：现有歌单列表逐行/首尾导航、新建/重命名/删除动作与渲染布局。
