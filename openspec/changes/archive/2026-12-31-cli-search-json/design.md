# Design: 搜索结果为 JSON 输出

## 关键决策

- **复用 `matchLibraryTracks`**：与 `--search`、`--search-queue`、`--search ... --export-out` 共用同一匹配函数，保证四种模式结果顺序与集合完全一致；不复制搜索语义。
- **字段选择与 `playlistTrackJSON` 对齐**：`id`、`artist`、`title`、`path`、`duration_ms`、`format` 与歌单曲目 JSON / 队列 JSON 同名字段一致，另加 `album` 便于外部按专辑分组；`artist` 使用 `cliTrackArtist`（清洗控制字符、为空回退专辑艺术家），`format` 使用 `jsonTrackFormat`（未知为 `Unknown`）。
- **新结构体 `searchJSONTrack`**：不复用 `playlistTrackJSON`，避免以后一方加字段牵动另一方契约。
- **互斥规则**：`--search-json` 作为独立一次性模式计入 `modeCount`，与 `--search` / `--search-queue` 共享冲突分支（`--search cannot be combined with other modes` 改为按实际旗标报错，或单独分支 `--search-json cannot be combined with other modes`）。选择独立 `searchJSONSet` 分支以给出准确提示。

## 备选方案

- 给 `--search` 加 `--json` 修饰旗标：与其他模式 `--xxx-json` 的既有习惯不一致，且会扩大 `--export-out` 组合规则，放弃。
