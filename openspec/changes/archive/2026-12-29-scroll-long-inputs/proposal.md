## Why

内联文本输入框（曲库搜索、歌单「添加曲目」搜索、歌单新建/重命名）的 `textinput.Width` 为 0。`bubbles/textinput` 只有在 `Width > 0` 时才会横向滚动（`offset/offsetRight`）；宽度为 0 时输入超过面板宽度的查询，`View()` 返回整串文本，随后被渲染层 `clipToWidth` 从右侧截断，光标与正在输入的尾部字符不可见，用户无法看到自己正在输入的内容。搜索框与设置面板编辑框已有可滚动的宽度设置，前者缺失。

## What Changes

- 渲染内联搜索输入行（曲库搜索、添加曲目面板）与歌单命名输入行时，按当前面板内宽减去提示/前缀占用后动态设置 `textinput.Width`，使长输入横向滚动并保持光标可见；宽度不足时下限 1。
- 更新 library-browsing 规格：内联输入框长查询横向滚动。
- 新增测试：输入超过面板宽度的长查询后，渲染行仍不超宽且视图中包含输入尾部文字。

## Capabilities

`library-browsing`：新增「内联搜索输入横向滚动」要求。

## Impact

- 代码：`internal/tui/render_tracklist_shared.go`、`internal/tui/render_tab_playlist.go`、`internal/tui/width_test.go`
- 短查询及正常宽度下的渲染不变（带 placeholder 时受 Width 影响可能显示省略号，需验证 golden）。
