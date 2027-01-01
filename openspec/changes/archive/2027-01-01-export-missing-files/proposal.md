# 缺失文件报告导出

## Why

`--missing-files[-json]` 与设置页 `Ctrl+R` 只报告缺失曲目，用户无法把缺失清单保存下来用于离线整理或脚本处理；对 `--missing-files` 套用 `--export-out` 自然补齐该能力，与其他只读列表一致。

## What Changes

- `--export-out <路径>` 新增配对模式 `--missing-files` / `--missing-files-json`：把过滤排序后的缺失曲目（`--query`、`--sort-by`、`--limit` 生效）按既有导出格式写出（默认 M3U；`--csv` 写共享 CSV；`--absolute` 可配合 M3U）。写出成功打印 `Exported N tracks to <路径>`，`--dry-run` 打印 `Would export N tracks to <路径>` 且不写文件。
- 校验放宽：`--export-out` 校验错误信息与 `--csv` / `--absolute` 允许列表同步提到 `--missing-files`。

## Capabilities

- `cli-launcher`：`--export-out` 与 `--missing-files[-json]` 配对导出。

## Impact

- 代码：`cmd/music-tui/cli_args.go`、`cmd/music-tui/cli_library.go`、`cmd/music-tui/main.go`。
- 文档：`README.md` 命令行表、`CHANGELOG.md`。

## Non-Goals

- 不改变 `--missing-files[-json]` 的文本/JSON 输出；不新增 TUI 键位。
