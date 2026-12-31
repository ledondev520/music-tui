# Design: 从歌单整单入队的命令行模式

## 关键决策

- **复用 `appendQueueIDs` 与 `lookupPlaylistForCLI`**：`--queue-playlist <名称>` 读取歌单曲目（`GetPlaylistTracks`），把 ID 交给既有 `appendQueueIDs`（跳过重复、打印 Queued 数）；歌单为空时输出 `Queued 0 tracks from <名称>`。fav 的显示名与 `runShufflePlaylist` 一致用 `Favorites`。
- **`--queue-playlist-next` 的插入语义**：TUI 的 `queue.playlist_play_next` 把整单插入到当前播放曲目之后；命令行没有当前播放曲目概念，也没有播放器，因此定义为插入到队列最前（队头），保持歌单顺序、跳过已存在 ID。若已有同批 ID 在队列中，新入队的曲目放在队头并保持歌单相对顺序，其余已有条目顺延。命名上用 `--queue-playlist-next` 明确“下一批播放”。
- **实现**：读取现有队列 `parseQueueIDs`，计算 `fresh = 歌单曲目中不在队列的 ID`，`newQueue = fresh ++ existing`，`saveQueueIDs`；打印 `Queued N tracks from <名称>`。

## 备选方案

- 单一 `--queue-playlist <名称> [--front]`：修饰旗标更好，但 `--queue-playlist-next` 与 TUI 键 `H` 的“下一首”命名对应，用户更易发现；保留两个独立模式与其他 `--xxx` 风格一致。
