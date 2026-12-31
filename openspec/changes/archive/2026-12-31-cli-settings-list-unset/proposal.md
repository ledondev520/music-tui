# Proposal: 设置项列表与删除命令行

## Why

已有 `--get-setting <键>` 与 `--set-setting <键>=<值>`，但无法列出全部设置（排查配置、备份导出 `settings` 内容、脚本迁移），也无法删除单个设置键（`--set-setting k=` 写入空串不等于删除，`--get-setting` 对缺失与空串都输出空行）。成熟 CLI（`git config --list` / `--unset`）提供完整读/删入口。

## What Changes

- 新增 `--list-settings`：按设置键升序打印每行 `键<TAB>值`，无设置时无输出并退出 0。
- 新增 `--list-settings-json`：输出 JSON 对象（键到值），无设置输出 `{}`。
- 新增可重复 `--unset-setting <键>`：在同一事务内删除列出的设置键，打印 `Removed N settings`（N 为实际删除的键数，缺失键不计）；键为空白、未提供或与其他一次性模式同时提供时退出 2。
- `Store` 新增 `AllSettings() (map[string]string, error)` 与 `DeleteSettings(keys ...string) (int, error)`（单事务、去重、空键忽略、返回实际删除行数）。

## Capabilities

- `cli-launcher`: 新增设置项列表（文本/JSON）与删除命令要求。

## Impact

- 受影响代码：`internal/store/db.go`、`internal/store/settings_batch_test.go`、`cmd/music-tui/main.go`（含帮助 Settings & data 组）、`cmd/music-tui/main_test.go`、`README.md`。

## Non-Goals

- 不提供按前缀删除（已有 `--clear-lyrics-offsets`）。
- 不提供设置项校验或 schema。
