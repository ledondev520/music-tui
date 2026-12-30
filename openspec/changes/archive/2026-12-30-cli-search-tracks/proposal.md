# Proposal: cli-search-tracks

## Why

TUI 内已有统一搜索语义（`s:` 艺术家、`a:` 专辑、`t:` 标题、`f:` 格式、`g:` 流派、`y:` 年份、默认多字段、空格 AND、引号短语），但命令行只能列出歌单或预置队列，无法在脚本中按同一语义检索曲库。用户经常需要「把匹配某艺术家的曲目批量加入队列」或「导出匹配结果」，命令行应提供与 TUI 一致的检索入口。

## What Changes

- 新增 `--search <query>` 一次性命令行模式：按与 TUI 相同的搜索语义（共享 `library.MatchTrackQuery` 相关实现）在曲库中查找曲目，按当前本地曲库排序方式（或参数？——见 design）输出，每行 `艺术家<TAB>标题<TAB>路径`（无匹配时输出 0 行并退出 0）；同时提供可重复的 `--queue` 组合：`--search <query> --queue <path>` 不允许混用（`--queue` 是精确路径预置），保持 `--search` 独立；可选 `--search-queue` 把匹配曲目按结果顺序追加到持久化播放队列并打印 `Queued N tracks`？——design 决定最小且一致的方案：`--search <query>` 仅检索打印；`--search-queue <query>` 把匹配结果按相同顺序入队（跳过已存在），打印 `Queued N tracks`。
- 参数冲突：`--search`/`--search-queue` 互斥，且与 `--export-playlist`/`--import-playlist`/`--list-playlists`/`--queue` 冲突；空查询作为参数错误；帮助输出列出这两个选项；`--search` 需要访问曲库前先按当前本地排序设置（`store.KeySortOrder`）排序？——为可预测性，保持曲库默认排序（`AllTracks` 顺序，即专辑艺术家→年份→专辑→曲目编号）并说明。
- 规格：`cli-launcher` 新增「曲库搜索命令行」需求（两个选项、输出格式、冲突与错误场景）。

## Capabilities

- `cli-launcher`

## Impact

- `cmd/music-tui/main.go`（flag 注册、help、runSearchTracks）、`cmd/music-tui/main_test.go`；README 命令行说明；在 `internal/library` 暴露查询匹配辅助或复用 tui 的匹配器（design 决定放到 library 包避免 main 依赖 tui 内部实现）。
