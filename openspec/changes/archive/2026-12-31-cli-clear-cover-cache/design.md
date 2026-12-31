# Design: 命令行管理封面缓存

## 关键决策

- **路径来源**：`store.CoverCacheDir()` 会 `MkdirAll` 创建目录；为保持只读模式无副作用，`--cover-cache-info` 仍调用它（目录存在与否都输出 0）但接受创建空目录——与 `--clear-lyrics-cache` 使用 `store.LyricsCacheDir()` 的既有行为一致（其目录创建在 `LyricsCacheDir` 内）。若不希望 info 创建目录，需新增只读路径函数；本轮沿用既有惯例保持一致。
- **统计口径**：`os.ReadDir` 遍历，忽略子目录；`--cover-cache-info` 统计全部普通文件数量与 `Info().Size()` 之和；`--clear-cover-cache` 删除全部普通文件并返回成功删除个数（`os.Remove` 忽略 `IsNotExist` 不应出现，因为来自 ReadDir）。
- **实现位置**：`cmd/music-tui/main.go` 新增 `coverCacheFiles(dir string) ([]os.DirEntry, error)` 或 `runCoverCacheInfo` / `runClearCoverCache(dryRun bool, ...)`；`--dry-run` 允许集合扩展 `clearCoverCacheSet`。

## 备选方案

- 复用 `CachedProvider` 风格在 `internal/store` 建 `CoverCache` 类型：跨包抽象过重，直接 `os.ReadDir` 即可。
