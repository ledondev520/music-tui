# Proposal: add-shuffle-playlist

## Why

歌单内已有上移/下移（`J`/`K`）调整顺序，但想把一个歌单随机重排（例如打乱收藏歌单里的听歌顺序或重新洗牌）只能手动一首首移动。成熟播放器（MusicBee、foobar2000）支持「随机排序歌单」。本轮在歌单曲目层增加 `S`（`playlist.shuffle`）：对当前打开的歌单曲目做 Fisher-Yates 洗牌并持久化为新的连续顺序，且可撤销?（不，保持简单：显示状态提示）。

## What Changes

- 存储：`Store.ShufflePlaylist(playlistID string) error`：事务内读取该歌单按 position 排序的全部有效曲目 ID，使用 `crypto/rand`? 为可测试性使用可注入的随机源：`ShufflePlaylistWithRand(playlistID string, intn func(int) int) error`，`ShufflePlaylist` 使用 `math/rand` 的 `rand.Intn`；用 Fisher-Yates 就地洗牌后以连续 position 0..n-1 重写；曲目数 <= 1 或歌单不存在时无操作返回 nil。
- TUI：新动作 `actionPlaylistShuffle ActionID = "playlist.shuffle"`，物理键 `S`（shift+s），仅在歌单曲目层作用域 `scopePlaylistTracks`（`scopeTracklist` 也包含该 scope 于曲目层栈中，但绑定只声明 `scopePlaylistTracks`，Local 曲目列表不受影响）；触发后调用 `cmdShufflePlaylist(pl.ID)`，重载曲目列表，状态栏显示 `Shuffled %d tracks` / `已随机重排 %d 首曲目`；过滤生效时清空过滤（顺序已变化，避免光标错位）后再洗牌；空歌单或单曲无操作提示? 无操作返回 nil。
- 帮助浮层与 README 键位表重新生成；README 功能表不新增行（归入歌单与收藏说明）。
- 规格：`playlist-management` 新增「歌单随机重排」需求；`keybinding-system` 新增「歌单随机重排键位」需求。

### Non-Goals

- 不提供随机重排撤销；不改变播放模式「随机」的队列行为；不修改 `queue.move_*`。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `playlist-management`: 歌单随机重排。
- `keybinding-system`: 歌单曲目层 `S` 绑定。

## Impact

- `internal/store/playlist.go`: `ShufflePlaylist` / `ShufflePlaylistWithRand`；`internal/store/playlist_test.go` 用例（洗牌为排列、单曲/空/未知无操作、重排后 position 连续）。
- `internal/tui/actions_playlist.go`: `cmdShufflePlaylist`；`internal/tui/context_playlist.go`: `actionPlaylistShuffle`；`internal/tui/keymap.go` / `i18n.go`。
- 测试：`internal/tui/playlist_shuffle_test.go`；README、golden、`CHANGELOG.md`。
