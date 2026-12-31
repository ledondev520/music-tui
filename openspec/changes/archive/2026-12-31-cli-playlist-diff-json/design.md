## Context

`runPlaylistDiff(st, srcName, targetName, common, onlyInTarget, stdout, stderr)` 已是唯一比较实现，直接内联了查询与三路过滤逻辑。新增 JSON 输出应共享同一份计算逻辑，避免文本/JSON 漂移。

## Goals / Non-Goals

- 行为兼容：现有 `--playlist-diff` 文本输出与退出码不变。
- JSON 字段与既有 `playlistTrackJSON` 保持一致，便于脚本复用。
- 不改 TUI；不写数据库。

## Decisions

- 抽取 `computePlaylistDiff(st, srcName, targetName, common, onlyInTarget) (result, ok)`，返回 `{source, target string; mode string; tracks []library.Track}` 并统一错误输出（`lookupPlaylistForCLI` / `st.GetPlaylistTracks` 错误写到 stderr 并返回 ok=false）。
- `runPlaylistDiff` 使用该 helper 打印文本（保持既有格式 `艺术家<TAB>标题<TAB>路径` 与 summary 行不变）。
- `runPlaylistDiffJSON` 使用同一 helper，`tracks` 用 `playlistTrackJSON` 编码（复用其字段与 `jsonTrackFormat`、`cliTrackArtist`、`DisplayTitle`）；JSON 对象顶层 `source`/`target`/`mode`/`count`/`tracks`，`json.MarshalIndent` 两空格缩进后换行。
- 校验改动：新增 `playlistDiffJSONSet := flagProvided(fs, "playlist-diff-json")`；`--playlist-diff` 与 `--playlist-diff-json` 互斥；`--against-playlist` 与 `--common`/`--only-in-target` 现在可配合任一 diff 模式，校验条件从 `playlistDiffSet` 扩展为 `playlistDiffSet || playlistDiffJSONSet`；两者同用时给出 `conflicting modes` 或显式 `--playlist-diff cannot be combined with --playlist-diff-json`。
- `modeCount` 计入 `playlistDiffJSONSet`；互斥 switch 增加 case；`cliArgs` 增加 `playlistDiffJSON string`。
