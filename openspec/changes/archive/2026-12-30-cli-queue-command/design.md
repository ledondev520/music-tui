# Design

- `cliArgs` 新增 `queuePaths []string`；`flag.FlagSet` 中多次 `--queue` 通过实现 `flag.Value` 的字符串切片收集。
- `main()` 在 `--list-playlists` 之后处理 `--queue`：调用 `runQueueTracks(st, paths, stdout, stderr)`。
- `runQueueTracks` 读取 `st.AllTracks()` 建立路径→ID 映射；对每个参数先 `filepath.Clean`，不在映射中（或 `library.IsSupportedAudio` 为假）即报错退出且不写；全部匹配后读取 `st.GetSetting(store.KeyQueueIDs)` 并用与 TUI 相同的 JSON 数组格式解码（空/非法视为空）、按输入顺序追加未存在的 ID（跳过重复），写回 `st.SetSetting(store.KeyQueueIDs, 编码后的 JSON)`；`json.Marshal` 空切片返回 `""` 与 TUI `encodeQueueIDs` 一致。输出 `Queued N tracks\n`。
- 默认 TUI 启动时 `loadSession` 已读取并恢复 `queue_ids`，无需改动。

## 验证

- `TestParseArgsQueue`（单次/多次、帮助包含、冲突）。
- `TestRunQueueTracksAppendsAndSkipsExisting`、`TestRunQueueTracksRejectsUnknownPath`、`TestRunQueueTracksMissingFile`。
