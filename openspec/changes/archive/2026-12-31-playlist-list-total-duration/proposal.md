# Proposal: playlist-list-total-duration

## Why

曲目列表头部只显示曲目数量（`N tracks`），不显示总时长。队列浮层已在标题栏显示总时长（`Total mm:ss` / `h:mm:ss`），成熟播放器（cmus、ncmpcpp、cmusfm、Spotify 桌面端）在曲库列表与歌单曲目头部都显示总时长，方便用户判断一张歌单/一次队列的时长。歌单曲目层（`Playlists > 名称` 曲目列表）与本地曲库曲目列表共用 `renderSharedTrackList`，统一在头部计数后追加总时长即可，无行为破坏。

## What Changes

- `TrackListContext` 新增可选回调 `TotalDuration func() time.Duration`：本地曲库曲目列表返回当前列表（过滤后）所有曲目时长之和（无曲目/时长为 0 返回 0）；歌单曲目列表返回当前歌单（过滤后）曲目时长之和。缺失/未知时长按 0 计。
- `renderSharedTrackList` 头部在计数标注后、过滤 chip / 右注记之前，若总时长 > 0 追加 ` · <时长>`（复用队列浮层的时长格式：`mm:ss`，一小时以上 `h:mm:ss`），作为普通文本与计数同样设色；当头部宽度不足时整行仍按现有逻辑裁剪，不换行、不超宽。
- 新增 i18n？无需：时长以 `formatQueueTotalDuration` 格式化，前后只加分隔符 `" · "`，本地化无差异（中英文均使用分隔符）。若希望本地化文案可在 `i18n.go` 增加 `track_list_total_duration`（`" · %s"` / `" · %s"`），本轮加 key 以便测试覆盖与文案可调。
- 规格：`library-browsing` 新增「曲目列表头部总时长」需求；`keybinding-system` 不受影响。README 功能表刷新一行。

## Capabilities

- `library-browsing`

## Impact

- `internal/tui/tracklist_context.go`（新回调字段）、`internal/tui/context_local.go`、`internal/tui/context_playlist.go`（实现回调）、`internal/tui/render_tracklist_shared.go`（头部拼接与宽度计算）、`internal/tui/i18n.go`（时长后缀模板）。
- 新增 `track_list_duration_test.go`；受影响 golden（`normal`、`zh-normal`、`search`、`playlist-tracks`、`collapsed` 等头部含计数者）与 profile goldens 刷新。
