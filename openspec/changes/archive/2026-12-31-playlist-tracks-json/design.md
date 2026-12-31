# Design: 歌单曲目 JSON 输出

## 决策

- 字段与 `--history-json` 的曲目对象保持一致（`id`/`artist`/`title`/`path`/`duration_ms`/`format`），方便脚本复用同一解析函数；不重复输出歌单名或歌单 ID（调用方已经知道请求的歌单）。
- 实现 `runPlaylistTracksJSON(st, name, stdout, stderr)` 放在 `runPlaylistTracks` 旁边，复用 `lookupPlaylistForCLI`；空结果用 `make([]..., 0, len(tracks))` 输出 `[]`。
- 参数校验与 `--playlist-tracks` 相同：空白名称退出 2；`modeCount` 纳入 `playlistTracksJSONSet` 并在冲突 `switch` 中显式分支；`--export-out` 校验只允许原有四个配合模式，所以 `--playlist-tracks-json X --export-out y` 退出 2。

## 备选

- `--playlist-tracks <名称> --json` 修饰开关：与现有 `-json` 后缀旗标风格不一致，弃用。
