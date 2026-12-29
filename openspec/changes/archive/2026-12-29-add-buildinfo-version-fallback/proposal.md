# Proposal

## Why

`go install github.com/lonsty/music-tui/cmd/music-tui@latest` 不会传递 `-ldflags`，通过该方式安装的用户运行 `--version` 只能看到 `dev`，无法确认实际安装的版本。成熟 Go 工具（如 goreleaser 产物、`go install` 分发项目）会在构建信息缺失注入值时回退读取 Go 的模块构建信息（`runtime/debug.ReadBuildInfo`）。

## What Changes

- `main.version` 保持构建期 `-ldflags` 注入优先；当仍为 `dev` 时尝试从 `debug.ReadBuildInfo()` 的 `Main.Version` 读取模块版本，读到非空且非 `(devel)` 时使用。
- 两者都不可用时保持输出 `dev`。
- 现有 `--version` / `-v` / `-h` / `--help` 与位置参数行为不变。
- 修正 `.gitignore` 的 `music-tui` 规则为 `/music-tui`：原规则会匹配目录 `cmd/music-tui/`，导致新增的 `cmd/music-tui/main_test.go` 无法被 Git 跟踪（上一个变更的测试文件因此丢失）。
- 补回 `cmd/music-tui/main_test.go`，覆盖版本解析、帮助、未知选项与位置参数。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `cli-launcher`: 版本号来源增加构建信息回退。

## Impact

- 仅 `cmd/music-tui/main.go` 与 `cmd/music-tui/main_test.go`。
- 不新增依赖（标准库 `runtime/debug`），无数据库变更。
