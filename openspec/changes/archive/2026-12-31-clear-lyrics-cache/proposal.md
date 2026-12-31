# Proposal: 清除在线歌词缓存命令行

## Why

在线歌词缓存写入 `~/.cache/music-tui/lyrics/`，30 天有效，但用户无法从命令行或界面主动清理（例如歌词源更新、缓存损坏或想强制重新拉取）。已有 `--clear-lyrics-offsets` / `--clear-history` 等清空命令先例，补齐歌词缓存清理入口。

## What Changes

- 新增 `--clear-lyrics-cache`：打开本地数据库后删除歌词缓存目录（`store.LyricsCacheDir()`，遵循 `XDG_CACHE_HOME`）下的全部缓存条目（`*.json` 与残留 `.cache-*.tmp` 临时文件），打印 `Cleared N lyrics cache entries`（N 为删除的缓存条目数）后退出 0；目录不存在视为 0 条并仍打印摘要。
- `CachedProvider` 新增 `ClearCache() (int, error)` 方法（删除 `*.json` 缓存文件并计数，临时文件一并清理但不计数）；`--clear-lyrics-cache` 通过该方法工作。
- 与其他一次性模式互斥，冲突退出 2；删除失败输出可读错误并以 1 退出。

## Capabilities

- `cli-launcher`: 新增清除在线歌词缓存命令要求。

## Impact

- 受影响代码：`internal/lyrics/cache.go`、`cmd/music-tui/main.go`（含帮助 Settings & data 组）、`cmd/music-tui/main_test.go`、`README.md`。

## Non-Goals

- 不清理单曲缓存（无单曲入口）。
- 不清理封面缓存（`~/.cache/music-tui/covers/`）。
