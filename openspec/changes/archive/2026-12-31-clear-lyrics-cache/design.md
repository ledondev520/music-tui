# Design: 清除在线歌词缓存命令行

## 决策

- `CachedProvider.ClearCache()`：`os.ReadDir(c.cacheDir)`，对 `*.json` 删除并计数，对 `.cache-*.tmp` 临时文件尝试删除但不计数；目录不存在（`os.IsNotExist`）返回 `(0, nil)`；其他读/删错误立即返回错误。
- `runClearLyricsCache` 构造 `NewCachedProvider(nil, dir)` 调用 `ClearCache()`；`dir` 由 `store.LyricsCacheDir()` 取得（会创建目录，因此先判断目录是否存在？`LyricsCacheDir` 自带 `MkdirAll`，那么“目录不存在视为 0 条”对 CLI 而言即新建空目录后 0 条，语义一致且与缓存写入路径一致）。测试中用临时 `XDG_CACHE_HOME` 控制目录位置。
- 输出格式 `Cleared N lyrics cache entries` 与 `Cleared N lyrics offsets` / `Cleared N history entries` 对齐。

## 备选

- 在 TUI 设置面板加“清除歌词缓存”字段：设置字段需要新增 i18n、布局与交互状态，CLI 先满足脚本/问题排查场景；后续需要再补 UI。
