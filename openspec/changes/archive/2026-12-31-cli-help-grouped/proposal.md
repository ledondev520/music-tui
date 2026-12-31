# Proposal: 按分组整理 CLI 帮助输出

## Why

`--help` 当前是 48 行扁平旗标列表，随着一次性命令增多（JSON 输出、批量歌单、会话/数据库工具），用户难以快速定位相关选项。成熟 CLI（git、gh）通常按主题分组并保持单行对齐。

## What Changes

- 将 `--help` 输出按主题分为 `General`、`Library`、`Playlists`、`Play queue`、`History & stats`、`Settings & data` 六组，组间空行，组内保持现有顺序与对齐宽度（额外把超长标签的列宽统一到 32 列以内）。
- 保持每个旗标行完整可 grep（不改旗标名与既有描述文本的关键词），现有测试对 `--help` 的字符串断言全部继续通过。
- 不改变任何参数解析与行为。

## Capabilities

- `cli-launcher`: 帮助输出内容要求更新（分组标题仍列出全部选项）。

## Impact

- 仅 `cmd/music-tui/main.go`（Usage 文本）与 `cmd/music-tui/main_test.go`（新增分组断言）。

## Non-Goals

- 不引入子命令体系。
- 不修改 `-h` 短旗标。
