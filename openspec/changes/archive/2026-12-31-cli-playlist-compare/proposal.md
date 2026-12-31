# Proposal: 歌单差集与交集命令行

## Why

歌单合并（`--merge-playlist`）与去重已有，但缺少比较两个歌单的入口：用户与脚本无法快速回答“歌单 B 独有哪几首”“两人的歌单重叠多少”。成熟播放器（foobar2000、MusicBee）都提供歌单比较/去重分析能力。

## What Changes

- 新增 `--playlist-diff <源歌单>` 配合 `--against-playlist <另一歌单>`：按曲目 ID 集合比较两个歌单（库内曲目），默认打印源歌单独有的曲目行 `艺术家<TAB>标题<TAB>路径` 与 `N tracks in <源> only`；加 `--common` 改为打印两歌单共有曲目行与 `N common tracks`；加 `--only-in-target` 改为打印另一歌单独有的曲目行与 `N tracks in <另一> only`。行顺序按该集合所选歌单的曲目顺序。
- 支持 `favorites`（不区分大小写）。
- 与所有其他一次性模式互斥，冲突退出 2；歌单不存在退出 1。

## Capabilities

- `cli-launcher`: 新增歌单比较命令行要求。

## Impact

- 受影响代码：`cmd/music-tui/main.go`（含帮助 Playlists 组）、`cmd/music-tui/main_test.go`、`README.md`。
- 复用 `lookupPlaylistForCLI`、`Store.GetPlaylistTracks` 与 `cliTrackArtist`。

## Non-Goals

- 不输出 JSON（先满足文本，后续需要再加）。
- 不修改任何歌单。
