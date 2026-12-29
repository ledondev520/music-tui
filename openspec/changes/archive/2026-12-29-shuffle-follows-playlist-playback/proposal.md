## Why

从歌单播放（`playlistPlayMsg`）会把 `filteredIdxs` 替换为歌单曲目顺序，但没有让随机播放顺序失效。处于随机模式时，`shuffleIDs` 仍是之前基于 Local 曲库列表生成的序列；歌单播放后触发下一首，随机模式继续沿旧的 Local 洗牌顺序跳过不在歌单里的曲目，而不是按歌单曲目重新洗牌。`applyFilter` 已经在过滤变化时清空 `shuffleIDs`，歌单播放路径遗漏了同样的失效处理。

## What Changes

- `Update` 处理 `playlistPlayMsg` 成功替换 `filteredIdxs` 后清空 `shuffleIDs`，使随机模式在下一次选曲前按歌单曲目顺序重建洗牌序列。
- 新增测试：随机模式下从歌单播放并触发下一首时，下一首选自歌单曲目且不包含歌单外曲目；歌单替换后 `shuffleIDs` 已失效。
- 更新 `playback-control` 规格，补充歌单播放后随机顺序跟随歌单的场景。

## Capabilities

- `playback-control`：随机播放序列跟随当前可见曲目列表的来源（歌单播放后按歌单曲目重建）。

## Impact

- 文件：`internal/tui/update.go`、`internal/tui/update_test.go`（或新测试）。
- 不受影响：非随机模式、歌单曲目顺序与已有过滤清空随机序列的行为。
