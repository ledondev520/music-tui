# Design

## Context

`main.version` 默认 `"dev"`，由 `-ldflags "-X main.version=..."` 注入。`go install github.com/lonsty/music-tui/cmd/music-tui@latest` 不传 ldflags，因此需要回退。

## Goals / Non-Goals

**Goals:**

- 注入值优先；未注入时读 `debug.ReadBuildInfo()` 的 `Main.Version`。
- 保持测试可控。

**Non-Goals:**

- 不改变构建脚本与 release workflow 的注入方式。
- 不引入 goreleaser 等新工具。

## Decisions

- 新增 `resolveVersion() string`：若 `version != "dev"` 返回注入值；否则读 `debug.ReadBuildInfo()`，`Main.Version` 非空且不为 `(devel)` 时返回它；否则返回 `dev`。
- 将 `buildInfoVersion func() string` 设为可替换函数变量，默认调用 `debug.ReadBuildInfo`，测试可替换验证回退路径。
- `--version` 输出改为 `music-tui <resolveVersion()>`。

## Risks / Trade-offs

- `go build` 本地编译（非 `go install`）的 `Main.Version` 为 `(devel)`，会正确回退到 `dev`。
- `debug.ReadBuildInfo` 在测试二进制中可能返回 `(devel)`，测试通过替换函数稳定断言。
