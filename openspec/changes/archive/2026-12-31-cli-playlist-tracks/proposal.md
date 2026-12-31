# Proposal: cli-playlist-tracks

## Why

一次性 CLI 已覆盖歌单的导出、导入、列表、重命名、删除与队列读写，但脚本无法查看某个歌单的曲目内容，也无法在不打开 TUI 的情况下把曲库曲目加入或移出歌单（例如构建脚本同步「稍后播放」歌单）。TUI 内 `a`/`x` 的加入与移除语义已经稳定，CLI 应复用同样的曲库路径匹配与歌单操作。

## What Changes

- `--playlist-tracks <名称>`：按歌单顺序逐行打印 `艺术家<TAB>标题<TAB>路径`（艺术家为空时回退专辑艺术家，与 `--search` 相同），最后打印 `N tracks`；歌单为空只打印 `0 tracks`。名称 `favorites` 对应内置收藏歌单。
- `--playlist-add <名称>` 配合可重复的 `--track <路径>`：把路径匹配的曲库曲目按参数顺序追加到歌单末尾（已在歌单中的跳过），打印 `Added N tracks to <名称>`。任一路径不在曲库或非受支持音频文件时整个命令失败且不修改歌单；缺少 `--track`、名称为空、与其他一次性模式混用时作为参数错误退出非 0。
- `--playlist-remove <名称>` 配合可重复的 `--track <路径>`：从歌单移除匹配曲目（已不在歌单的跳过），打印 `Removed N tracks from <名称>`；路径校验失败时不修改歌单。
- 规格：`cli-launcher` 新增「歌单曲目命令行」需求；README 与 `--help` 刷新。

## Capabilities

- `cli-launcher`

## Impact

- `cmd/music-tui/main.go`：新 flag、参数校验与冲突计数、`runPlaylistTracks` / `runPlaylistAddTracks` / `runPlaylistRemoveTracks` 与共享路径解析辅助；`cmd/music-tui/main_test.go` 新用例；README 功能表。
