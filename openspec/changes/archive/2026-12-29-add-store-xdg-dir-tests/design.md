## Context

`DataDir` 读取 `XDG_DATA_HOME`，为空时取 `os.UserHomeDir()` + `.local/share`；`CoverCacheDir`/`LyricsCacheDir` 同理使用 `XDG_CACHE_HOME`。Go 测试中 `t.Setenv("HOME", ...)` 会改变 `os.UserHomeDir()`（Unix）。

## Goals / Non-Goals

- Goals：覆盖两条 XDG 分支与目录创建。
- Non-Goals：不修改环境变量语义。

## Risks / Trade-offs

- 测试修改 HOME 时使用 `t.Setenv` 自动恢复，不影响其他测试。
