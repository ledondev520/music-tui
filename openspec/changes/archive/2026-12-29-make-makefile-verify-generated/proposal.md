# Proposal

## Why

CI 已通过 `go generate ./...` + `git diff --exit-code` 校验 README 键位生成块，本地 `make` 没有对应入口；开发者改键后无法用一条本地命令自查，参考常见 Go 项目在 Makefile 提供 verify/generate 目标。

## What Changes

- Makefile 增加 `generate`（运行 `go generate ./...`）与 `verify`（generate 后 `git diff --exit-code`）。
- 不改代码。

## Capabilities

无。

## Impact

- 仅 `Makefile` 与 `CONTRIBUTING.md` 的门禁列表。
