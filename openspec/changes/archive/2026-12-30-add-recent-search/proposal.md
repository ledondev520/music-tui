# Proposal: add-recent-search

## Why

队列浮层、歌单列表与曲库曲目列表都已支持 `/` 实时过滤，但最近播放浮层（`5`）在历史上限 200 条时仍只能滚动查找。成熟播放器（Spotify、Apple Music 的最近播放）都提供关键词过滤。为最近播放浮层增加过滤，并把三个浮层/列表搜索共享输入框时的 scope 判定改为以当前浮层状态为准，避免在歌单 Tab 上打开队列/最近播放搜索时被歌单作用域误路由。

## What Changes

- 最近播放浮层支持 `/`（`library.search`）打开共享搜索输入框，按标题/艺术家（大小写不敏感子串）实时过滤显示行；只隐藏不匹配的行，不修改 `recentTracks`、历史记录或播放统计。
- 过滤态下导航（`j`/`k`/`g`/`G`/`PgDn`/`PgUp`）移动显示光标；`Enter` 播放显示光标对应的真实历史曲目并关闭浮层；`e`/`E`/`L` 入队与收藏作用于显示光标对应的真实曲目；`C` 清空历史同时清除过滤。
- 浮层头部在输入态显示搜索输入行与输入态 footer，关闭输入后过滤仍生效时显示过滤 chip；无匹配时显示本地化无结果空态与清除提示；`Esc` 在输入态取消并清除过滤，输入关闭且过滤生效时 `Esc` 先解析为 `library.clear_filter`，再次按 `Esc` 才关闭浮层。
- 历史刷新（重新打开、播放后重新加载、清空）后过滤按最新列表重算并夹紧显示光标；重新打开浮层保留已生效的过滤与查询词。
- 修复共享输入框作用域误判：歌单曲目/歌单列表搜索作用域仅在 `overlaySearch` 激活时成立；队列与最近播放搜索作用域按各自的浮层搜索状态判定，因此在歌单 Tab 上打开队列或最近播放搜索会正确过滤对应浮层。
- 键位注册表：`overlay.recent` 作用域加入 `library.search`（`/`），并在过滤可见时把 `Esc` 解析为 `library.clear_filter`（条件绑定位于 `replay.close` 之前）。规格：`playback-history` 新增最近播放浮层搜索需求；`keybinding-system` 新增最近播放浮层搜索绑定需求。

### Non-Goals

- 不改变历史记录写入/去重/上限与播放统计；不新增按时间段过滤。
- 不支持队列/最近播放过滤的前缀语法扩展（沿用标题/艺术家子串）。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `playback-history`: 最近播放浮层过滤。
- `keybinding-system`: 最近播放浮层搜索与清除过滤键位。

## Impact

- `internal/tui/state.go`: `RecentState` 增加 `rFiltered []int`、`rQuery string`；`model.go`: `overlayRecentSearch`。
- `internal/tui/recent.go`: `recentViewLen`/`recentIndexOf`/`recentTrackAt`/`applyRecentFilter`/`refreshRecentFilter`/`clearRecentFilter`/`recentFilterVisible`/`recentSearchScope`；`handleRecentAction` 经显示映射操作。
- `internal/tui/keymap.go`: `library.search` 加入 `scopeOverlayRecent`；条件 `library.clear_filter`；activeScopes 识别 `overlayRecentSearch`。
- `internal/tui/keys.go`/`keys_search.go`/`update.go`: `globalAction(actionSearch)` 最近播放分支、`handleRecentSearchAction`、`forwardToInput` 与 `overlaySearch` 转发分支；歌单搜索 scope 增加 `overlaySearch` 判定。
- `internal/tui/render_overlays.go`: `renderRecentOverlay` 搜索头、过滤 chip、空态、显示窗口与映射；`render.go` 分派 `overlayRecentSearch`。
- 测试：新增 `internal/tui/recent_search_test.go` 与歌单 Tab 上队列搜索回归用例；刷新 README 生成表与 golden；CHANGELOG。
