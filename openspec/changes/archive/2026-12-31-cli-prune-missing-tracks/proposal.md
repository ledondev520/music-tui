## Why

`--missing-files` 报告曲库中文件已不存在的曲目，但用户只能手工逐条处理；新增 `--prune-missing` 提供一键清理（数据库记录 + 歌单引用 + 历史 + 统计 + 歌词偏移），并支持 `--dry-run` 预览。

## What Changes

- 新增一次性模式 `--prune-missing`：调用 `Store.PruneMissing`（保留所有存在路径曲目，删除缺失曲目并同步清理歌单引用、播放历史、累计统计与歌词偏移）。
- 支持 `--dry-run` 打印 `Would remove N missing tracks` 而不写库。
- 非试运行打印 `Removed N missing tracks`。
- `--missing-files` / `--missing-files-json` 的判定口径复用（`os.Stat` 失败即缺失）。
- 帮助（Library 组）、README、测试、spec delta 更新。

## Impact

- `cmd/music-tui/main.go`（flag、校验、dispatch、help、`runPruneMissing`）
- `cmd/music-tui/main_test.go`（help flag 列表）
- `cmd/music-tui/main_prune_missing_test.go`（新增测试）
- `README.md`、`CHANGELOG.md`、`openspec/specs/cli-launcher/spec.md`
