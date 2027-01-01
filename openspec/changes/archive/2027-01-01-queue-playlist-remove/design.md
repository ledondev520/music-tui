# 设计

- `cli_args.go`：`queueRemovePlaylist stringListFlag`（`--queue-remove-playlist`，可重复），空元素校验与其他 `--remove-*` 一致；加入 `modeCount`、`--dry-run` 允许列表与冲突 switch（`--queue-remove-playlist cannot be combined with other modes`）；帮助行在 `--queue-remove` 附近。
- `cli_queue.go`：`runQueueRemovePlaylist(st, names, paths []string, dryRun bool, stdout, stderr)`：读取队列 ID 与曲库；对每个名称用 `lookupPlaylistForCLI` 取歌单（失败返回 1 并已输出错误），取 `GetPlaylistTracks` 的 ID 集合；与 `runQueueRemove` 合并为共享 `removeQueueIDs(st, drop map[string]struct{}, dryRun, stdout, stderr)`（`--queue-remove` 的路径解析结果转为 drop 集合后调用），保持现有输出文案不变。
- `main.go`：在 `queueRemove` 分派处当两者任一存在时合并调用。

## 文档职责

- 行为契约：`openspec/specs/cli-launcher/spec.md`。
- 用户文档：`README.md` 命令行表。
- 变更记录：`CHANGELOG.md`。
