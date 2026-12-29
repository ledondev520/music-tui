# Design

## Context

`cmd/music-tui/main.go` 目前直接读取 `os.Args[1]` 作为音乐目录（见 `resolveMusicDir`），没有参数解析，也没有版本信息。现有 `build.sh` 与 release 工作流使用 `-ldflags="-s -w"`，未注入版本字符串。

## Goals / Non-Goals

**Goals:**

- 标准 `flag` 包解析，支持版本与帮助选项，未知选项报错退出。
- 版本号可由构建注入，开发构建显示 `dev`。
- 保持现有位置参数行为。

**Non-Goals:**

- 不引入 cobra/urfave 等新依赖。
- 不改变 TUI 内行为、键位与持久化。

## Decisions

- **使用 `flag.NewFlagSet("music-tui", flag.ContinueOnError)`**：标准库即可满足，参考 `ripgrep` / `fzf` 的单一工具参数模型，避免为新依赖付成本。
- **版本变量 `var version = "dev"`**：构建时用 `-X main.version=v0.3.6` 注入；`--version` 输出 `music-tui <version>`。
- **参数解析放在 `main()` 最前**：版本/帮助/错误路径不打开数据库、不初始化音频。
- **`build.sh` 与 release 工作流注入版本**：优先使用 `git describe --tags --always --dirty`，便于本地构建也能识别版本；release 使用 `${{ github.ref_name }}`。
- **测试**：把解析逻辑抽成 `parseArgs(args []string, out, errOut io.Writer) (run bool, musicDir string, code int)`，在 `cmd/music-tui/main_test.go` 直接测版本/帮助/未知选项/目录参数。

## Risks / Trade-offs

- `-v` 此前不是选项，若未来有其它用途需再评估；当前无冲突。
- 位置参数以首个非 flag 参数为准，后续多余参数忽略或报错？选择报错提示，避免静默忽略。
