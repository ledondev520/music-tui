# Proposal

## Why

`go mod tidy` 报告 `golang.org/x/sync` 已无引用（indirect 未使用），模块文件与实际依赖不同步。

## What Changes

- 运行 `go mod tidy`，移除未使用的 `golang.org/x/sync` 并同步 `go.sum`。
- 不改代码行为。

## Capabilities

无。

## Impact

- 仅 `go.mod`、`go.sum`。
