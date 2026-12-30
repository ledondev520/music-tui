# Proposal: playlist-export-search

## Why

歌单列表层按 `w` 只能导出光标选中的单个歌单。成熟播放器（foobar2000、MusicBee）支持把当前 view / 过滤结果批量导出为播放列表文件，方便一次性备份或迁移若干歌单。本轮为歌单列表新增「导出过滤结果」动作：列表搜索过滤生效时，把全部匹配的歌单分别导出为独立 M3U 文件。

## What Changes

- 新增动作 `playlist.export_filtered`（`W`，仅 `playlist.list`）：当歌单列表过滤生效时，把过滤结果中的全部歌单各自导出为独立 M3U 文件（与 `playlist.export_m3u` 相同的 `<data dir>/exports/<safe name>.m3u` 命名与 `#EXTM3U` 内容），完成后状态栏显示本地化汇总提示（导出数量与目标目录）；过滤未生效时行为等同于 `playlist.export_m3u`（导出光标选中歌单）。
- 行为：导出过程中保持过滤与光标不变；同名歌单由 `SanitizeFilename` 后重名时依次追加 `-2`、`-3` 后缀避免覆盖；任一歌单写出失败时状态栏显示本地化错误并保留已写出的文件；空过滤结果时状态栏显示无匹配提示。
- 规格：`playlist-management` 新增「导出过滤后的歌单」需求；`keybinding-system` 新增「歌单过滤导出键位」需求。
- README 与 CHANGELOG。

### Non-Goals

- 不改变单个歌单导出动作 `w` 与命令行导出行为。
- 不合并多个歌单到同一文件。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `playlist-management`: 批量导出过滤歌单。
- `keybinding-system`: `W` 在歌单列表解析为 `playlist.export_filtered`。
