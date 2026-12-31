# Proposal: favorite-marker-queue-recent

## Why

第 388 轮在本地曲库与歌单曲目列表行首加上了收藏心形标记列（`FavoriteState` 缓存）。队列浮层、最近播放浮层与最常播放浮层同样显示曲目行，却仍无收藏状态指示：用户在这三个浮层里看不到正在播的队列项或历史曲目是否已收藏，按 `L` 后也无行内确认。成熟播放器（Spotify 队列/历史列表）在队列行上同样显示已喜欢标记。把同一标记列扩展到三个浮层，复用已加载的 `FavoriteState` 与 `favoriteMark`。

## What Changes

- `renderQueueOverlay`、`renderRecentOverlay`、`renderTopPlayedOverlay` 的行首：当收藏集合已加载（`favoriteSetReady`）时，在既有行前缀（队列序号/播放图标、历史序号、最常播放序号）前加入 2 列 `favoriteMark(t.ID)`（已收藏实心心形，未收藏空白），并在行宽计算与对齐名（`rowW`、`timeColW` 等）中计入这 2 列；未加载时不加列，既有 golden 输出不变。
- 上述浮层内按 `L`（`library.like`）的路径当前对 queue 浮层未绑定：为 `library.like` 增加 `scopeOverlayQueue`，并在 `handleQueueAction` 中实现 `actionAddToPlaylist` 类似的目标逻辑：`likeTarget` 在队列浮层返回 `queueCursorTrack()`；切换后的 `favoriteChangedMsg` 沿用第 388 轮的 `setFavoriteMembership` 即时刷新。
- 规格：`library-browsing` 新增「浮层曲目收藏标记」需求；`keybinding-system` 新增「队列浮层收藏键位」需求；footer 槽位、README 与帮助 golden 刷新。

## Capabilities

- `library-browsing`
- `keybinding-system`

## Impact

- `internal/tui/render_overlays.go`（三个浮层的行首标记与宽度）、`keymap.go`（`library.like` scopes 增加 `scopeOverlayQueue`）、`keys.go`（`likeTarget` 队列浮层分支）、`queue.go`（可选处理 `actionLike` 无需特判，global 已处理）、新测试 `overlay_favorite_marker_test.go`、README 与 golden。
