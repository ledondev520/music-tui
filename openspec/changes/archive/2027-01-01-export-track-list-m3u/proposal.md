# 曲目列表与歌单曲目导出 M3U

## Why

几乎所有浮层（队列、最近播放、最常播放、重复曲目、收听统计）和歌单列表、分组视图都已有 `w` 导出 M3U，但最常用的两个曲目列表——本地曲库曲目列表与歌单曲目列表——反而不能导出当前显示内容：用户无法把搜索过滤后的曲库结果或歌单曲目直接保存成 M3U 播放列表，只能绕路到命令行或歌单列表。

## What Changes

- 本地曲库曲目列表新增 `w`（`library.export_m3u`）：把当前显示的曲目（遵守格式偏好与搜索过滤，按当前排序与显示顺序）写出到 `<数据目录>/exports/<库标题>.m3u`（英文 `Library.m3u`、中文 `音乐库.m3u`），状态栏显示导出路径。
- 歌单曲目列表新增 `w`（`library.export_m3u`）：把当前显示的曲目（遵守搜索过滤与显示顺序）写出到 `<数据目录>/exports/<歌单名>.m3u`。
- 两者共用 `library.export_m3u` 动作 ID，仅在 `scopeLocalTracks` 与 `scopePlaylistTracks` 绑定到 `w`；分组视图与其他浮层的既有 `w` 绑定不受影响。空列表写出仅含 `#EXTM3U` 头的文件。

## Capabilities

- `keybinding-system`：本地曲目列表与歌单曲目列表 `w` 键位。
- `library-browsing`：本地曲目列表导出。
- `playlist-management`：歌单曲目列表导出。

## Impact

- 代码：`internal/tui/keymap.go`、`internal/tui/i18n.go`、`internal/tui/context_local.go`、`internal/tui/context_playlist.go`。
- 文档：`README.md`（功能特性、生成键位表）、`CHANGELOG.md`。
- 不受影响：导出格式（`library.WriteM3U`）、其他导出名称、歌单列表 `w`/`W`、分组视图 `w`/`W`。

## Non-Goals

- 不新增批量 `W` 导出；不改变导出文件命名去重规则；不改动播放状态或队列。
