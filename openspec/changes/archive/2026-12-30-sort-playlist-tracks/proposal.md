# Proposal: sort-playlist-tracks

## Why

歌单曲目目前只能逐首 `J`/`K` 移动或 `S` 随机重排，没有按字段排序的能力；成熟播放器（MusicBee、foobar2000、Strawberry）都支持把歌单按标题、艺术家、专辑、年份、时长或格式排序并写回歌单顺序。本轮在歌单曲目层级新增排序动作，循环切换排序方式并将结果持久化到歌单。

## What Changes

- 存储：`Store.ReorderPlaylist(playlistID string, ids []string) error` 在单个事务内把歌单位置改写为给定顺序（`ids` 必须恰好是当前歌单中仍存在的曲目集合，重复或缺失/未知 ID 报错且不改动歌单），位置连续重写为 0..n-1。
- TUI：新增动作 `playlist.sort`（`o`，仅 `playlist.tracks` 作用域）；每次触发按本地曲库同一套循环顺序（艺术家/专辑 → 标题 → 专辑 → 年份 → 时长 → 格式）切换歌单排序方式，按新方式对歌单曲目排序并调用 `ReorderPlaylist` 持久化；排序保留相同曲目集合，清除歌单搜索过滤，光标跟随排序前选中的曲目，状态栏显示本地化排序名称（复用 `sort_status` 模板）。歌单排序方式仅在本次会话内循环，不影响本地曲库的排序方式与持久化值。
- 规格：`playlist-management` 新增「歌单曲目排序」需求；`keybinding-system` 新增「歌单排序键位」需求。
- README 歌单行与生成键位表（`go generate`）更新；CHANGELOG。

### Non-Goals

- 不修改本地曲库排序（`library.cycle_sort`）行为与持久化。
- 不新增随机/降序切换或排序方向反转。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `playlist-management`: 歌单曲目按字段排序并持久化。
- `keybinding-system`: `o` 在歌单曲目层级解析为 `playlist.sort`。

## Impact

- `internal/store/playlist.go`: `ReorderPlaylist`；`playlist_test.go` 用例。
- `internal/tui/context_playlist.go`、`actions_playlist.go`、`keymap.go`、`keymap_display.go`、`state.go`、`i18n.go`：动作处理、状态、文案。
- 测试：`internal/tui/playlist_sort_test.go`；README、golden、CHANGELOG。
