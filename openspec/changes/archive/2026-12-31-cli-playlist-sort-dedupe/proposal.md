# Proposal: cli-playlist-sort-dedupe

## Why

TUI 歌单曲目层支持按字段排序（`o`，`playlist.sort`）与复制歌单（`y`），命令行已能列出/增删歌单曲目，但脚本无法排序或复制歌单。维护自动化歌单（按标题/年份整理、复制出派生歌单）需要这两个操作，且排序复用 TUI 的 `library.SortTracks` 语义（含 tie-break）与持久化顺序，保证 TUI 与 CLI 结果一致。

## What Changes

- 新增 `--sort-playlist <名称>` 配合 `--sort-by <字段>`（`title`、`album`、`year`、`duration`、`format`、`added`、`artist_album`，与 `library.SortOrderKey` 一致）：读取歌单曲目并 `library.SortTracks` 后按新顺序写回（`ReorderPlaylist`），向标准输出打印 `Sorted N tracks in <名称> by <字段>` 并退出 0；空歌单打印 `Sorted 0 tracks in <名称> by <字段>` 不写库。未知字段、名称为空白、缺少 `--sort-by` 或 `--sort-playlist` 作为参数错误退出非 0；歌单不存在或收藏歌单（内置只读？收藏歌单允许排序？与 TUI 一样允许排序收藏歌单吗——TUI 歌单曲目层 `o` 对收藏歌单也可用；CLI 同样允许）时分别输出可读错误或正常排序。
- 新增 `--copy-playlist <名称>` 配合可选 `--copy-to <新名称>`：调用 `store.DuplicatePlaylist` 复制歌单（默认名称 `<原名> (copy)` / 递增后缀，与 TUI `y` 一致），向标准输出打印 `Copied <原名> to <新名>` 并退出 0；`--copy-to` 无 `--copy-playlist`、名称为空白、歌单不存在、与其它一次性模式同时提供时作为参数错误/可读错误退出非 0。
- 规格：`cli-launcher` 新增「歌单排序与复制命令行」需求；README 与 `--help` 刷新。

## Capabilities

- `cli-launcher`

## Impact

- `cmd/music-tui/main.go`：新 flag、校验、`runSortPlaylist` / `runCopyPlaylist`；`cmd/music-tui/main_test.go` 新用例；README 功能表。
