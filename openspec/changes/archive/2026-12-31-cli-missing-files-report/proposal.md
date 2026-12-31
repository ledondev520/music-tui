# Proposal: 报告曲库中已丢失的音频文件

## Why
`--sync` 会从数据库删除磁盘上不存在的曲目（及其歌单关联、历史与统计）。用户在执行同步或移动硬盘前无法先查看“曲库里哪些文件的路径已经不在磁盘上”，一旦同步运行不可撤销。成熟媒体管理器（beets `missing`、LMS 清理缺失文件预览等）都提供只读的缺失文件报告，让用户在清理前确认。

## What Changes
- 新增一次性只读模式 `--missing-files`：打开本地数据库，按曲库默认顺序（`AllTracks` 顺序）检查每首曲目路径是否存在于文件系统，对缺失的曲目向标准输出打印 `艺术家<TAB>标题<TAB>路径` 行，最后打印 `<N> missing files`（全部存在时只打印 `0 missing files`），退出 0。
- 新增 `--missing-files-json`：输出 JSON 数组（无缺失为 `[]`），每项 `{id, artist, title, album, path, format, duration_ms}`，字段口径与 `--search-json` 一致（artist 为空回退专辑艺术家并清理标签，未知格式为 `Unknown`）。
- 两模式互斥并与其他一次性模式互斥（退出 2）；读取数据库失败输出可读错误并以 1 退出；不修改任何数据、不启动 TUI、不初始化音频。
- 帮助（Library 组）、README 命令行表与测试同步更新。

## Capabilities
- `cli-launcher`：新增「缺失文件报告命令行」与「缺失文件报告 JSON 命令行」需求。

## Impact
- `cmd/music-tui/main.go`（旗标、`cliArgs`、互斥校验、帮助、`collectMissingFiles` / `runMissingFiles` / `runMissingFilesJSON`）、`cmd/music-tui/main_test.go`、`README.md`、`CHANGELOG.md`。

## Non-Goals
- 不新增 TUI 界面入口。
- 不删除数据库记录或文件（清理仍由 `--sync` 负责）。
