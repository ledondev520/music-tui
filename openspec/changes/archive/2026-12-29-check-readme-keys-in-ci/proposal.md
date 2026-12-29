# Proposal

## Why

README 的键位表由 `go generate ./...`（`cmd/genkeys`）从键位注册表生成，但 CI 只跑 gofmt/build/vet/test，不校验生成块是否与注册表一致；改键后忘了重新生成只有本地 `TestReadmeKeys...` 捕获（如存在），CI 本身无兜底。成熟 Go 项目通常用 `git diff --exit-code` 校验生成物。

## What Changes

- CI 的 `test` job 增加一步：`go generate ./...` 后 `git diff --exit-code`，确保 README 生成块与注册表一致。
- 不改变代码。

## Capabilities

无。

## Impact

- 仅 `.github/workflows/ci.yml`。
