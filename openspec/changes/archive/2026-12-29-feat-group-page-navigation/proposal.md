## Why

曲目列表（Local 曲目、歌单曲目）与队列浮层都已支持 `PgDn / Ctrl+D` 与 `PgUp / Ctrl+U` 按可见高度翻页，但分组视图（Albums / Artists）只支持逐行与首尾跳转。专辑/艺术家非常多时翻页缺失与其它列表不一致。

## What Changes

- 键位注册表把 `nav.page_down` / `nav.page_up` 加入 `scopeGroup`。
- `handleGroupAction` 处理 `actionNavPageDown` / `actionNavPageUp`：分组视图的可见高度与 `renderGroupList` 一致（`innerH - 2` 头部行，至少 1 行），光标按页移动并夹紧到 `[0, len(groups)-1]`。
- 新增测试：分组视图翻页移动、夹紧与空分组安全。
- 更新 `keybinding-system` 与 `library-browsing` 规格（翻页动作覆盖分组视图），重新生成 README 键位表。

## Capabilities

- `library-browsing`：分组视图支持与曲目列表一致的翻页键。
- `keybinding-system`：`nav.page_down` / `nav.page_up` 绑定覆盖 `scopeGroup`。

## Impact

- 文件：`internal/tui/keymap.go`、`internal/tui/groups.go`、`internal/tui/handlers_more_test.go`（或新测试）、`README.md`（`go generate`）。
- 不受影响：现有分组导航、渲染布局。
