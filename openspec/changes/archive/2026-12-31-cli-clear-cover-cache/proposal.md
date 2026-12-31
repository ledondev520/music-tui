# Proposal: 命令行管理封面缓存

## Why

封面缓存写入 `~/.cache/music-tui/covers/`（按路径 SHA256 命名的 jpg），曲库删除或文件移动后旧缓存会无限累积；在线歌词缓存已有 `--clear-lyrics-cache` 与 `--dry-run` 预览，封面缓存却没有任何命令行查看或清理手段，用户只能手动 `rm -rf`。成熟工具（如 `beets` 的 cache 命令、各类 `--clean` 旗标）都提供缓存占用查看与清理。

## What Changes

- 新增 `--cover-cache-info`（文本）：打印 `Cover cache: N files, X`（N 为 `covers/` 下普通文件数，X 为总大小，使用 `library.FormatFileSize` 人类可读），最后退出 0；目录不存在按 0 files、0 B。
- 新增 `--clear-cover-cache`：删除 `covers/` 下全部普通文件，打印 `Cleared N cover cache entries`（N 为删除的文件数；临时文件或非普通文件也不计），退出 0。
- `--dry-run` 扩展支持这两个新模式的 `--clear-cover-cache`：打印 `Would clear N cover cache entries`，不删除任何文件；`--cover-cache-info` 本身只读，`--dry-run` 与其组合仍报参数错误？——为保持 `--dry-run` 仅用于破坏性模式的规则，`--cover-cache-info` 不接受 `--dry-run`。
- 两者与其他一次性模式互斥退出 2；帮助（Settings & data 组）与 README 更新。

## Capabilities

- `cli-launcher`: 新增封面缓存查看与清理命令行要求。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。

## Non-Goals

- 不按曲库引用关系只清孤儿封面（整目录清空即可由 --sync 重新生成）。
- 不清理 8-bit 转换临时目录（退出时自动清理）。
