# Proposal: playlist-favorites-filter

## Why

本地曲库的「仅收藏」筛选（`F`）在曲目列表、下钻与专辑/艺术家分组视图可用，但歌单曲目层级明确被排除。用户在长歌单中想只看已收藏曲目时只能打开收藏歌单，无法保留歌单上下文与顺序。成熟播放器（如 Spotify、Apple Music 的播放列表「喜欢的歌曲」过滤）在歌单内同样提供收藏过滤，因此把同一 `F` 筛选扩展到歌单曲目层级。

## What Changes

- 歌单曲目层级（`playlist.tracks`）把 `F`（`library.only_favorites`）绑定为独立的歌单内仅收藏筛选：只显示当前歌单中已在收藏歌单内的曲目；再次按下恢复全部曲目。
- 筛选为会话内状态，SHALL NOT 读写本地曲库的 `favorites_only` 设置，也不影响本地曲库视图。
- 与歌单搜索 `/` 可组合（同时满足查询与收藏）；标题显示 `Favorites only` / `仅收藏` 标签；状态栏给出 `Favorites only: on/off` 瞬态提示；筛选可见时 `Esc` 先清除筛选（查询与仅收藏一并清除），否则返回歌单列表。
- 收藏集合加载完成或收藏变更（单曲、整组、整单切换）后，若歌单仅收藏筛选生效则自动重算列表并夹紧光标。
- 离开歌单曲目层级或打开另一歌单时清除该筛选。

## Capabilities

- `library-browsing`: 扩展「仅收藏筛选」需求到歌单曲目层级。
- `keybinding-system`: 扩展「仅收藏筛选键位」需求到 `playlist.tracks` 作用域。

## Impact

- 代码：`internal/tui` 状态、过滤、按键、渲染与 i18n（复用既有文案键），README 功能表与生成键位表。
- 规格：更新 `openspec/specs/library-browsing/spec.md` 与 `openspec/specs/keybinding-system/spec.md` 对应需求。
- 不受影响：本地曲库 `favorites_only` 设置持久化、各浮层、CLI、store 层。

## Non-Goals

- 不持久化歌单内仅收藏筛选状态。
- 不为歌单列表层级、队列或其他浮层新增收藏筛选。
