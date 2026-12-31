# 按查询增删歌单曲目的 --sort-by / --limit

## Why
`--playlist-add-search` 与 `--playlist-remove-search` 目前把查询匹配的全部曲目按曲库默认顺序加入 / 移出歌单；脚本想只追加排序后的前 N 首匹配曲目（如最新添加的 5 首）时没有与其他写入模式一致的 `--sort-by` / `--limit` 支持。

## What Changes
- `--playlist-add-search <名称>` 与 `--playlist-remove-search <名称>` 支持 `--sort-by <字段>`（曲库排序字段）与 `--limit <N>`：查询匹配结果先稳定排序并截断为前 N 首，再执行追加 / 移除；`--dry-run` 预览计数与实际写入数量均为处理后的数量。
- 帮助行、校验文案、README、CHANGELOG 与测试同步。

## Capabilities
- `cli-launcher`：扩展按查询增删歌单曲目模式对修饰旗标的支持。

## Impact
- 代码：`cmd/music-tui/cli_args.go`、`cli_playlist.go`、`main.go` 与测试。
- 文档：`README.md`、`CHANGELOG.md`。

## Non-Goals
- 不改变未提供修饰旗标时的既有行为。
