# Design

- `cliArgs` 增加 `sync bool`；flag `--sync`（Bool）。计入 `modeCount`，冲突消息 `--sync cannot be combined with other modes`；帮助文本新增一行 `  --sync                     sync the music library and exit`。
- 目录解析（`effectiveSyncDir(st, arg)`）：位置参数 `arg` 非空时使用它；否则读取 `store.KeyMusicDir`；仍为空时使用 `resolveMusicDir("")`。当持久化键为空且解析出的目录非空时写回 `store.KeyMusicDir`（与 TUI 首次启动一致）。位置参数不覆盖已保存的目录（与 TUI 现有行为一致）。
- `runSync(st, dir, stdout, stderr) int`：
  - `os.Stat(dir)` 校验存在且为目录，失败 `music-tui: sync: <err>` 退出 1（`store.SyncDir` 本身也会返回该错误但不写库；这里提前检查以获得统一错误消息）。
  - `coverDir, _ := store.CoverCacheDir()`；`added, updated, deleted, firstErr := store.SyncDir(context.Background(), dir, st, coverDir, nil)`。
  - `firstErr != nil` 时向 stderr 输出 `music-tui: sync warning: <err>`（非致命，扫描继续）。
  - 统计同步后曲库总数 `tracks, _ := st.AllTracks()`；向 stdout 打印 `Synced N tracks (A added, U updated, D removed)` 并退出 0。
- 规格：新增「曲库同步命令行」需求与场景（首次同步、增量更新与移除、缺失/非目录目录失败、与其它模式冲突、位置参数覆盖本次目录）。
- README 功能表「曲库持久化」或命令行括号部分更新。

## Verification

- `cmd/music-tui/main_test.go`：`TestParseArgsSync`（解析/帮助/冲突/位置参数）；`TestRunSyncAddsUpdatesAndRemoves`：在临时目录写真实音频？不必——`SyncDir` 需要可解析的音轨；`library` 支持格式需真实文件。测试用空目录（同步成功 0 首，exit 0）+ 预先 `UpsertTrack` 一个路径指向已删除文件验证 `deleted=1` 并被移除（SyncDir 会 prune）。再验证已存在且 mtime 一致不被删除。缺失目录 exit 1 且数据不变。`resolve` 目录写入 `KeyMusicDir` 的测试。
- 全套门禁。
