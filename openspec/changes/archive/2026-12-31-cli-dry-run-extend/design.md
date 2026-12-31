# Design: --dry-run 覆盖全部写模式

## 关键决策
- **统一的 `dryRun bool` 参数**：沿用现有 11 个模式的函数签名风格，为以下函数追加 `dryRun bool` 参数并放在 `stdout, stderr` 之前：`runSortPlaylist`、`runShufflePlaylist`、`runCopyPlaylist`、`runMergePlaylist`、`runRenamePlaylist`、`runDedupePlaylist`、`runDedupeAllPlaylists`、`runQueueMove`、`runQueueReverse`、`runSortQueue`、`runQueueFromPlaylist`、`runPlaylistSearchMutation`。调用点（main.go dispatch 与 main_test.go）同步更新。
- **只读预览实现方式**：在每个函数完成与真实执行相同的查找/校验/排序计算后，若 `dryRun` 则打印 `Would ...` 前缀的同一摘要并提前返回；不调用任何写 store 方法。
- **复制预览的唯一名**：`--copy-playlist Road --dry-run` 打印 `Would copy Road to Road (copy)`，不实际创建；真实执行时若重名会得到 `(copy 2)`，预览取当前状态下真实执行会使用的名称（从 `store` 侧提供只读的唯一名解析函数 `UniqueCopyName`，真实路径 `DuplicatePlaylistNamed` 与预览共用，避免重复逻辑漂移）。但由于 store 包无导出，预览直接用现有 store 查询通过新增只读方法 `PreviewDuplicateName(playlistID, copyName string) (string, error)` 返回，或从 `st.GetPlaylists()` 计算。实现选择：新增 store 方法 `UniqueCopyName(playlistID, copyName string) (string, error)`，`DuplicatePlaylistNamed` 改为调用它，预览也调用它——单一来源。
- **合并到不存在目标**：预览沿用真实执行的规则（目标不存在时 `CreatePlaylistFromTrackIDs` 以 unique 名追加），打印 `Would merge M tracks into <unique name>`，其中 unique 名用新的只读 `UniquePlaylistName(base string) (string, error)` 计算，不创建歌单。
- **队列移动/反转/排序/入队**：从 `st.GetSetting(KeyQueueIDs)` 读取并计算数量，不写回。`--queue-move` 预览需要校验路径在库、曲目在队列（同真实），并打印 `Would move <标题> to position <to+1>`（to 夹紧到 [0, len-1]）。
- **按查询增删**：`runPlaylistSearchMutation` 在循环中计数 `changed` 但不调用写方法（dry-run 时只统计差异：add 统计不在歌单中的匹配数，remove 统计在歌单中的匹配数）。
- **`--dry-run` 允许列表**：`parseArgsFull` 中把允许的模式集合扩充，`--dry-run` 单独或与其它模式同用仍是退出码 2；帮助文本 `--dry-run` 描述更新为通用预览说明；README 更新。
- **dedupe-all**：dry-run 下每个歌单打印 `Would deduplicate <名称>: remove N tracks`，末行 `Would deduplicate P playlists: remove N tracks`。

## 备选方案
- 通过临时数据库副本执行再丢弃：实现简单但会写盘且慢，不采用。
- 每个模式写两套函数：重复逻辑，不采用。

## 跨文档
- `README.md`：`--dry-run` 行与修饰旗标说明；`openspec/specs/cli-launcher/spec.md` 通过 delta 更新；`CHANGELOG.md` 记录。
