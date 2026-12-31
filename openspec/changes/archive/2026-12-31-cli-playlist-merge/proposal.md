# Proposal: cli-playlist-merge

## Why

命令行已支持歌单导入/导出/增删/排序/复制，但常见脚本需求「把两个歌单合并成一个」仍要手工导出再拼 M3U。`--playlist-add` 只接受 `--track` 路径，无法一次把另一歌单的全部曲目并入目标歌单。添加 `--merge-playlist` 可复用现有 `GetPlaylistTracks` / `AddTrackToPlaylist` 语义，一次完成合并且按目标顺序去重。

## What Changes

- 新增 `--merge-playlist <源名称>` 配合必需的 `--into-playlist <目标名称>`：把源歌单（按源歌单顺序、只含仍在曲库中的曲目）追加到目标歌单末尾，已在目标歌单中的曲目跳过；目标歌单不存在时以源歌单名称为基础创建新歌单（重名自动数字后缀）并把全部曲目写入。向标准输出打印 `Merged N tracks into <目标名称>` 并退出 0。`--merge-playlist` 与 `--into-playlist` 必须成对出现，任一为空白、源与目标为同一歌单、与其它一次性模式同时提供时作为参数错误退出非 0；源歌单不存在、读写失败输出可读错误并退出非 0 且不修改任何歌单。
- 目标歌单名称允许 `favorites` 映射内置收藏歌单；源歌单可以是 `favorites`。
- 规格：`cli-launcher` 新增「歌单合并命令行」需求；README 与 `--help` 刷新。

## Capabilities

- `cli-launcher`

## Impact

- `cmd/music-tui/main.go`：新 flag、校验、`runMergePlaylist`；`cmd/music-tui/main_test.go` 新用例；README 功能表。
