# Tasks

## 1. 固化流程配置

- [x] 1.1 在 `openspec/config.yaml` 的 `rules` 中写入 proposal / specs / design / tasks 的编写规则
- [x] 1.2 在 `openspec/config.yaml` 的 `operations` 中写入 apply 与 archive 的 guidance（archive 前同步 `CHANGELOG.md`、版本号只升第三位、运行 `openspec validate --strict`）
- [x] 1.3 更新 `CLAUDE.md`：删除与 `CONTRIBUTING.md` / `ARCHITECTURE.md` 重复的门禁与代码约束，改为链接；保留协作模式、委派规则与 OpenSpec 入口；加入版本号约束

## 2. 文档去重与边界整理

- [x] 2.1 重写 `CONTRIBUTING.md`：只保留环境、提交前门禁、提交与评审；代码约束改为引用 `ARCHITECTURE.md`
- [x] 2.2 更新 `ARCHITECTURE.md`：删除 §6 重复验证块并指向 `CONTRIBUTING.md`，保持分层、状态所有权、不变量与扩展检查清单为唯一来源；核对 “Last verified” 日期
- [x] 2.3 压缩 `README.md` 开发段为一行指向 `CONTRIBUTING.md` 的链接，用户文档正文不动
- [x] 2.4 检查四份文档不再存在重复的构建门禁与代码约束（grep 核对）

## 3. CHANGELOG 与版本

- [x] 3.1 在 `CHANGELOG.md` 补充 `[Unreleased]` 期间已合入变更的记录（键位重设计、openspec 归档等），不修改已有版本号
- [x] 3.2 核对 `CHANGELOG.md` 不包含任何未经用户要求升到第二位的版本号

## 4. 验证

- [x] 4.1 运行 `openspec validate establish-openspec-baseline --strict`
- [x] 4.2 运行 `CGO_ENABLED=1 go build ./...`、`CGO_ENABLED=1 go vet ./...`、`CGO_ENABLED=1 go test ./...` 全绿。4.1 期间修复 `keymap_consistency_test.go` 中 `TestConsistencySpecActionIDs`：原 glob 指向已归档的 `openspec/changes/redesign-shortcut-system/`，改为读取 `openspec/specs/*/spec.md` 并要求至少 6 份。

## Workflow follow-up

- 归档本变更：`openspec archive establish-openspec-baseline`，5 份新 capability 进入 `openspec/specs/`。
- 归档后将 `CHANGELOG.md` 中本次文档/规格整理记录到 `[Unreleased]` 的 Changed/Added。
