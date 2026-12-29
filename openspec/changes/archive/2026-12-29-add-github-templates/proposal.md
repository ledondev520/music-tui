# Proposal

## Why

仓库作为开源项目缺少 Issue 模板与 PR 模板（`.github/` 下只有 workflows），贡献者提交问题与 PR 时缺少稳定的信息结构；这与成熟 Go 开源项目（如 `bat`、`fzf`）的贡献流程不一致。

## What Changes

- 新增 `.github/ISSUE_TEMPLATE/bug_report.yml`、`feature_request.yml`、`config.yml`（禁用空白 issue）。
- 新增 `.github/pull_request_template.md`，要求填写验证命令与输出摘要、关联 OpenSpec change。
- 不改变代码与行为规格。

## Capabilities

无。

## Impact

- 新增 `.github/` 模板文件；不影响构建与测试。
