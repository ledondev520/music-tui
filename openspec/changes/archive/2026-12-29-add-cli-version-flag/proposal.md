# Proposal

## Why

`music-tui` 是命令行应用，但 `cmd/music-tui/main.go` 没有 `--version` 或 `-h` 处理：传入 `-h` 会被当成音乐目录。用户与脚本无法确认安装的版本，也无法在命令行查看用法；这与常见 CLI 工具（如 `fzf`、`bat`、`ripgrep`）的惯例不符。

## What Changes

- 新增 `-version` / `--version` / `-v` 输出程序版本号后退出 0。版本号来自构建时注入的 `main.version`（`-ldflags "-X main.version=..."`），未注入时显示 `dev`。
- 新增 `-h` / `--help` 输出简明用法后退出 0。
- `build.sh` 与 release 工作流在构建时注入 `main.version` 为 git tag（无 tag 时用 `git describe --always`）。
- 保留现有位置参数语义：首个非 flag 参数仍为音乐目录。
- 不改变 TUI 内任何行为与键位。

## Capabilities

### New Capabilities

- `cli-launcher`: 命令行入口的版本输出、帮助文本与参数解析语义。

### Modified Capabilities

无。

## Impact

- `cmd/music-tui/main.go`、新增单元测试、`build.sh`、`.github/workflows/release.yml`、`README.md`。
- 不新增依赖，无数据库变更。
