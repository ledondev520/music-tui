# Proposal: 修复 CHANGELOG 头部损坏与条目错位

## Why

多轮提交把新条目插入 `CHANGELOG.md` 时误以开头的 Keep a Changelog 说明行为锚点，导致说明行的 Markdown 链接被拆断（`本文件遵循 [Keep - ...` / `a Changelog](...)`），8 条 `### Added` 条目漂移到 `## [Unreleased]` 之前；另有两处多余空行。文件不再符合 Keep a Changelog 结构，也没有测试防止回退。

## What Changes

- 恢复完整的 Keep a Changelog 说明行。
- 把漂移在文件头部的 8 条条目按时间顺序移回 `### Added` 正文（`Multi-token search` 之后、`Seek status feedback` 之前）。
- 清理 `### Added` 与 `### Fixed` 两处多余空行。
- 在 `cmd/genkeys` 单测中新增 CHANGELOG 结构校验：说明行完整、仅存在已知标题、条目只在标题之下、无空行夹在条目中间、无重复标题。
- 不改变任何运行时代码或行为。

## Capabilities

无行为变化；`skip_specs: true`。

## Impact

- 仅 `CHANGELOG.md` 与 `cmd/genkeys/main_test.go`。

## Non-Goals

- 不重排/重新分类现有条目（如把 Added 中的修复类条目移到 Fixed）。
- 不改版本号或归档历史提交。
