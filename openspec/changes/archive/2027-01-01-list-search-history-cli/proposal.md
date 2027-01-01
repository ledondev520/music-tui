# CLI 查看持久化搜索历史

## Why

搜索查询历史已持久化到设置键 `search_history`（JSON 字符串数组，最新在前）且在 TUI 搜索输入可通过 `Ctrl+P` / `Ctrl+N` 回退前进，CLI 还有 `--clear-search-history`，但用户无法在命令行查看已保存的历史内容，只能通过 `--get-setting search_history` 看原始 JSON。

## What Changes

- 新增只读模式 `--list-search-history`（文本）与 `--list-search-history-json`（JSON 数组）：按共享解析规则解码 `search_history` 设置（去空白、去重、上限 50），文本每行输出一条查询并附带 `<N> search history entries` 摘要，JSON 输出字符串数组（空时为 `[]`）；支持 `--query <查询>`（共享子串匹配查询文本）、`--sort-by text|length`（默认保持最新在前；`text` 按大小写不敏感字典序，`length` 按长度升序、同长保持原顺序）与 `--limit <N>`。
- 与 `--clear-search-history`、`--list-lyrics-offsets[-json]` 一致：与其他一次性模式互斥（退出 2），不修改任何数据；帮助、README 与 `--sort-by` 校验同步。

## Capabilities

- `cli-launcher`：搜索历史列表模式。

## Impact

- 代码：`cmd/music-tui/cli_args.go`、`cmd/music-tui/cli_common.go`、`cmd/music-tui/cli_lyrics.go`、`cmd/music-tui/main.go`。
- 文档：`README.md`、`CHANGELOG.md`。

## Non-Goals

- 不改变 `search_history` 存储格式、TUI 历史行为或 `--clear-search-history`。
