# Proposal: add-to-playlist-search

## Why

「添加到歌单」浮层（`a`）在歌单很多时只能逐行 `j`/`k`/`g`/`G`/翻页查找目标歌单；歌单列表层与歌单曲目层早已支持 `/` 实时过滤，但选择目标歌单的浮层仍缺少过滤入口。成熟播放器（如 Spotify「Add to playlist」对话框）在歌单选择器中提供搜索框，因此为浮层补上 `/` 搜索。

## What Changes

- 在「添加到歌单」浮层（`overlay.add.list`）按 `/`（`library.search`）打开浮层内搜索输入：复用共享输入框与统一搜索语义（大小写不敏感、AND、引号短语、字段前缀按名称子串匹配、`-` 排除），实时过滤浮层内歌单行。
- 过滤态下导航（`j`/`k`/`g`/`G`/翻页）与确认（`Enter`）作用于显示行对应的真实歌单；确认后仍保留过滤条件供下次打开。
- 输入态 `Enter` 确认当前显示行，`Esc` 取消输入并清除浮层查询（保留浮层打开）；输入关闭且过滤生效时 `Esc` 先清除过滤、再按 `Esc` 关闭浮层。
- 过滤生效且输入关闭时浮层标题旁显示查询词与 `library.clear_filter` 键位提示；无匹配时显示包含查询词的本地化空态与清除提示。
- 新建歌单流程（`N`）、歌单列表加载刷新与游标夹紧均在过滤视图上正确工作。
- 帮助浮层与 README 生成键位表列出浮层搜索绑定。

## Capabilities

- `playlist-management`: 新增「添加到歌单浮层搜索」需求。
- `keybinding-system`: 新增「添加到歌单浮层搜索键位」需求。
- `library-browsing`: 扩展「搜索语义统一」到该浮层。

## Impact

- 代码：`internal/tui` 的 `OverlayState`、浮层按键处理、渲染与 i18n（复用既有搜索文案键），README 功能表。
- 规格：`openspec/specs/playlist-management/spec.md`、`keybinding-system/spec.md`、`library-browsing/spec.md`。
- 不受影响：歌单数据、CLI、store 层、其他浮层搜索行为。

## Non-Goals

- 不把搜索过滤结果用于新建歌单名称。
- 不改动歌单列表层与歌单曲目层的搜索实现。
