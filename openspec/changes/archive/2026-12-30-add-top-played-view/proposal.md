# Proposal: add-top-played-view

## Why

上一轮为曲目信息浮层加入了单曲播放统计，但累计统计（`track_stats`）没有全局视图，用户无法看到“最常听的歌”。成熟播放器（MusicBee 统计视图、foobar2000 Playback Statistics、Strawberry）都提供按播放次数排序的统计列表。本轮新增「最常播放」浮层：按累计播放次数降序展示曲目与次数/最近时间，支持重播、入队与清空统计。

## What Changes

- 存储：`store.PlayStatEntry{Track, PlayCount, LastPlayedAt}`；`Store.TopPlayedTracks(limit int) ([]PlayStatEntry, error)`：`track_stats JOIN tracks` 仅返回曲库中仍存在的曲目，按 `play_count DESC, last_played_at DESC` 排序，limit <= 0 取前 50；无记录返回空。新增 `Store.ClearPlayStats() error`（删除全部 `track_stats`，不影响历史）。
- TUI：新增浮层状态 `overlayTopPlayed`（及搜索输入态 `overlayTopPlayedSearch`，与队列/最近/歌单共享输入模式的既有三种方式一致）与 `topPlayedLoadedMsg`。
- 新动作 `library.top_played ActionID = "library.top_played"`，全局绑定 `6`（scopeGlobal，当前 6 未用；数字键 1-5 已占用）；打开浮层异步加载统计并聚焦。
- 浮层展示：标题「最常播放 / Most played」，每行 `序号 标题 · 艺术家  次数 最近相对时间`（复用 `formatRelativePlayedAt`），无统计时显示本地化空态；支持逐行/首尾/翻页导航、`Enter` 播放并关闭、`e`/`E` 入队、`x`? 清空统计键用 `C`（`library.top_played_clear` 仅浮层作用域，与队列/最近浮层 `C` 清空一致）；`/` 打开搜索并用统一搜索语义（`matchTrackQuery`）过滤显示行；`Esc` 级联清除过滤再关闭；`f`? 无。
- 规格：`playback-history` 新增「最常播放浮层」需求（含搜索、清空统计、导航与操作）；`keybinding-system` 新增「最常播放键位」需求。

### Non-Goals

- 不修改 `track_stats` 表结构或 `RecordPlayAt`；不持久化浮层过滤。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `playback-history`: 最常播放浮层与清空统计。
- `keybinding-system`: `6` 与浮层键位。

## Impact

- `internal/store/history.go`: `PlayStatEntry`、`TopPlayedTracks`、`ClearPlayStats`；`history_test.go` 用例。
- `internal/tui/model.go`: `overlayTopPlayed` / `overlayTopPlayedSearch`；`state.go`: `TopPlayedState`；`top_played.go`（新文件）：加载、过滤、导航、操作；`keys.go` / `keymap.go` / `update.go` / `render.go` / `render_overlays.go`；`i18n.go`。
- 测试：`internal/tui/top_played_test.go`；README、golden、CHANGELOG。
