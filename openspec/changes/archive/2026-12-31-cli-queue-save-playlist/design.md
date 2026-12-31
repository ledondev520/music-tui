# Design: 队列保存为歌单命令行

## 参数

`--save-queue-playlist <name>` 为字符串 flag（必须带值，与 `--import-playlist` 风格一致）：`flagProvided` 但去空白后为空 → 退出 2（`music-tui: --save-queue-playlist requires a playlist name`）。计入 `modeCount` 实现互斥。

## 行为

读取 `store.KeyQueueIDs` 并用 `parseQueueIDs` 解码（保持顺序与未知 ID）；`Store.CreatePlaylistFromTrackIDs(name, ids)` 会跳过不在曲库中的 ID 并返回实际加入数，名称冲突由 `uniquePlaylistName` 追加 ` (2)` 等后缀。成功打印 `Saved N tracks to <实际名称>`；读取或写入失败输出 `music-tui: save queue playlist: …` 并以 1 退出。队列为空时 `ids` 为空切片，仍创建空歌单。
