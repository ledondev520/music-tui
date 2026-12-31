# Proposal: 搜索结果为 JSON 输出

## Why

`--search <查询>` 只输出制表符分隔的文本行，脚本与外部工具（如播放器启动器、编辑器插件、AI 助手）要解析艺术家/标题中的制表符或换行时容易出错。其他一次性查询模式（`--stats`、`--list-playlists`、`--playlist-tracks`、`--history`、`--top-played`、`--queue-tracks`、`--track-info`、`--sync`）均已有对应的 `--*-json` 变体，只有 `--search` 缺失。成熟 CLI 工具（fzf、fd、ripgrep）都把机器可读输出作为一等公民。

## What Changes

- 新增 `--search-json <查询>`：打开本地数据库后使用与 `--search` 相同的查询语义（字段前缀、多词 AND、引号短语、大小写不敏感）与曲库默认排序，输出 JSON 数组（无匹配输出 `[]`），每项含 `id`、`artist`（清除控制字符、为空回退专辑艺术家）、`title`、`album`、`path`、`duration_ms`（毫秒）、`format`（未知为 `Unknown`）。
- 空查询、与其他一次性模式（含 `--search`、`--search-queue`、`--export-out`）同时提供时作为参数错误退出 2；读取失败退出 1。
- 帮助文本（Library 组）追加 `--search-json <query>` 说明；README 功能行补充。

## Capabilities

- `cli-launcher`: 新增搜索 JSON 命令行要求。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。
- 不影响 TUI 行为、数据库结构或查询语义。

## Non-Goals

- 不支持 `--search-json` 与 `--export-out` 组合。
- 不改变 `--search` 文本输出格式。
