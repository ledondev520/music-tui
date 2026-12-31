## Context

`Store.CreateUniquePlaylist` 拒绝空白与保留名 `favorites`。`resolveCLITrackIDs(st, paths, stderr)` 解析 `--track` 路径并校验全部存在（与 `--playlist-add` 一致）。`Store.AddTrackToPlaylist` 使用 `INSERT OR IGNORE`，重复 ID 自动跳过。

## Goals / Non-Goals

- 复用 `resolveCLITrackIDs` + `CreateUniquePlaylist` + `AddTrackToPlaylist`，不新增 store 方法。
- 保持无 `--track` 时的输出 `Created playlist <name>` 完全不变。

## Decisions

- `runCreatePlaylist(st, name string, paths []string, stdout, stderr io.Writer) int`：
  - 保留名检查（`strings.EqualFold(trimmed, favorites)` → 退出 1，先行，不解析路径）。
  - `len(paths) > 0`：先 `resolveCLITrackIDs`（失败 1，不创建歌单），再 `CreateUniquePlaylist`，再按序去重后逐个 `AddTrackToPlaylist(pl.ID, id, 0)`（位置随追加递增；`AddTrackToPlaylist(...,0)` 追加末尾）。
  - 摘要：无 `--track` → `Created playlist <name>`；有 → `Created playlist <name> (N tracks)`。
- 校验：`trackSet && !playlistAddSet && !playlistRemoveSet && !createPlaylistSet` → 错误 `--track requires --playlist-add, --playlist-remove or --create-playlist`；`(playlistAddSet || playlistRemoveSet) && len(paths)==0` 保持；`--create-playlist` 与 `--playlist-add` 同用已被 modeCount/legacyCount 冲突拦截。
- dispatch：`runCreatePlaylist(st, cli.createPlaylist, cli.playlistTrackPaths, ...)`。
