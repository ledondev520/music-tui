# Proposal: save-queue-as-playlist

## Why

播放队列是临时的，用户精心排好的待播顺序在清空、退出或重启后就会消失。成熟播放器（foobar2000、MusicBee、Strawberry）都支持把当前队列另存为歌单，让临时编排变成可持久复用的歌单。本轮在队列浮层增加 `s`（`queue.save_playlist`）把完整队列按顺序保存为新歌单，并显示状态栏提示。

## What Changes

- 存储：`Store.CreatePlaylistFromTrackIDs(name string, ids []string) (Playlist, int, error)`：过滤出仍存在于曲库的曲目 ID（保持顺序、去重），以不重名名称创建歌单并写入连续 position（0..n-1）；命名冲突时依次使用 ` (2)`、` (3)` 后缀；空名报错。把 `ImportPlaylist` 的唯一命名逻辑抽成共享辅助 `uniquePlaylistName(base)`。
- TUI：`actionQueueSavePlaylist ActionID = "queue.save_playlist"`，物理键 `s`，仅 `scopeOverlayQueue`（与既有 `/`、`x`、`C`、`u`、`J/K`、`g/G`、`Enter` 不冲突）；触发时把当前队列的真实全部曲目（过滤态下不保存过滤子集）按顺序保存为名为 `Queue`（本地化 `队列`）的歌单，重名自动加数字后缀；成功后状态栏显示 `Saved %d tracks to %s` / `已将 %d 首曲目保存到 %s`，失败显示本地化错误；空队列时提示 `Queue is empty` / `队列为空` 且不创建歌单。队列内容、过滤与光标保持不变，浮层保持打开。
- 帮助浮层与 README 键位表由注册表重新生成；README 功能表更新。
- 规格：`playback-queue` 新增「队列保存为歌单」需求；`keybinding-system` 新增「队列浮层保存键位」需求。

### Non-Goals

- 不修改 `queue.clear`、清空撤销与队列持久化行为；不支持在浮层内自定义歌单名（命名后缀自动处理重名）。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `playback-queue`: 队列另存为歌单。
- `keybinding-system`: 队列浮层 `s` 绑定。

## Impact

- `internal/store/playlist.go`: `CreatePlaylistFromTrackIDs`、`uniquePlaylistName`（`ImportPlaylist` 复用）；`internal/store/playlist_test.go` 用例。
- `internal/tui/queue.go`: `actionQueueSavePlaylist` 处理与 `cmdSaveQueuePlaylist`、`queueSavedMsg`；`internal/tui/update.go` 消息处理；`internal/tui/keymap.go` / `i18n.go`。
- 测试：`internal/tui/queue_save_playlist_test.go`；`README.md`、golden、`CHANGELOG.md`。
