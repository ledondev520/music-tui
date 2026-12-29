# Tasks

## 1. 版本回退与 .gitignore 修复

- [x] 1.1 `cmd/music-tui/main.go` 新增 `resolveVersion()`：注入值优先，否则 `debug.ReadBuildInfo` 的 `Main.Version`（忽略空与 `(devel)`），否则 `dev`
- [x] 1.2 `cmd/music-tui/main_test.go` 覆盖注入值、构建信息回退与 `dev` 回退
- [x] 1.3 `.gitignore` 将 `music-tui` / `playtest` 改为 `/music-tui` / `/playtest`，避免匹配 `cmd/music-tui/` 目录；确认 `git check-ignore cmd/music-tui/main_test.go` 无输出

## 2. 验证

- [x] 2.1 `gofmt / go vet / go test ./...`
- [x] 2.2 二进制冒烟 `--version`
- [x] 2.3 `openspec validate add-buildinfo-version-fallback --strict`

## Workflow follow-up

- 归档并 squash 合并到 `origin/master`。
