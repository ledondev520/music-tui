# Proposal: cli-search-export

## Why

命令行已有 `--search <查询>`（打印匹配曲目）与 `--export-playlist <名称> [--export-out <路径>]`（导出歌单为 M3U），但无法把搜索结果直接导出为 M3U。脚本化场景（生成收藏子集歌单、分享某艺术家合集）需要「按搜索语义筛选 → 写出 M3U」的一步组合，与现有 `--export-queue <路径>`（导出队列）形成完整的导出能力。

## What Changes

- 允许 `--search <查询>` 与 `--export-out <路径>` 组合：此时不打印逐曲目清单，而是把匹配曲目按曲库默认顺序写出扩展 M3U 文件（复用 `library.WriteM3U` 原子写），向标准输出打印 `Exported N tracks to <路径>` 并退出 0；无匹配时写出仅含 `#EXTM3U` 头的文件并退出 0；写失败时向标准错误输出可读错误退出非 0。
- `--export-out` 仍必须配合 `--export-playlist` 或 `--search` 之一，单独提供仍是参数错误；`--search` 与 `--search-queue` 互斥、与 `--export-playlist` 等其它一次性模式继续冲突。
- 规格：`cli-launcher` 修改「歌单导出命令行」中缺少名称的场景措辞与「曲库搜索命令行」互斥描述，新增「搜索导出命令行」需求；帮助文本与 README 功能表更新。

## Capabilities

- `cli-launcher`

## Impact

- `cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。
