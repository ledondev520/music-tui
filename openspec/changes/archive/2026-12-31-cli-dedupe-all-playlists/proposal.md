# Proposal: 全部歌单去重命令行

## Why

`--dedupe-playlist <名称>` 只能逐歌单去重，批量清理大曲库时脚本需要遍历 `--list-playlists-json` 再逐个调用；重复歌单（复制/合并后）场景缺少“全部歌单一次去重”的入口，且对 `favorites` 逐条处理也繁琐。

## What Changes

- 新增 `--dedupe-all-playlists`：打开本地数据库后用与 `--dedupe-playlist` 相同的语义（小写 `artist\x00album\x00title` 标识，同一歌曲保留最高音质，音质相同保留首次出现）对每个用户歌单（含内置收藏，若存在）去重并持久化，逐歌单打印 `Deduplicated <名称>: removed N tracks`，最后打印 `Deduplicated M playlists: removed K tracks` 汇总（M 为歌单数、K 为移除总数）后退出 0；无重复时去重句 N=0 且仍输出。
- 与 `--dedupe-playlist` 及所有其他一次性模式互斥，冲突退出 2；读写失败时输出可读错误并退出 1。

## Capabilities

- `cli-launcher`: 新增全部歌单去重命令行要求。

## Impact

- 受影响代码：`cmd/music-tui/main.go`（含帮助输出 Playlists 组）、`cmd/music-tui/main_test.go`、`README.md`。
- 复用 `runDedupePlaylist` 的去重逻辑：抽取共享辅助 `dedupePlaylistTracks(st, playlistID) (keptIDs []string, removed int, err error)`。

## Non-Goals

- 不跨歌单去重（仅歌单内）。
- 不删除空歌单。
