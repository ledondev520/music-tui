## Context

现有 `main()` 混合了参数、IO 与字符串替换逻辑，`strings.Index` 边界检查在 `main` 中无法测试。

## Goals / Non-Goals

- Goals：替换逻辑可单测；生成文件字节级结果与当前完全一致（README diff 为空）。
- Non-Goals：不改 `tui.ReadmeKeyTables()` 输出格式；不改 CI 步骤。

## Decisions

- `replaceGeneratedBlock(src, table)` 复用原 `i < 0 || j < 0 || j < i` 校验与拼接格式：`src[:i+len(begin)] + "\n\n" + strings.TrimRight(table, "\n") + "\n\n" + src[j:]`。
- `main` 用 `flag.String("readme", "../../README.md", ...)` 或 `os.Args[1]`？为不引入额外输出变更，`go generate` 无参仍走默认路径；使用 `flag` 简单且无参数时行为不变。
- 测试 `main` 不直接运行（os.Exit），只测 `replaceGeneratedBlock`。

## Risks / Trade-offs

- 低风险：纯提取函数，默认路径与输出格式保持不变；运行 `go generate ./...` 验证 README 无 diff。
