## Why

收藏歌单（Favorites）是内置歌单，但收藏的批量增删目前只有逐路径的 `--favorite <路径>` / `--unfavorite <路径>`，想“收藏所有爵士曲目”或“取消收藏某个艺术家”只能用 `--playlist-add-search favorites --query ...` 这类通用歌单命令，而它按 `--sort-by` / `--limit` 截断且跳过规则与收藏一致——功能存在但不直观，用户也容易误写错保留名的大小写。同时 `--favorite` 与 `--unfavorite` 不能组合，无法一次用同一查询一加一减。参考成熟播放器/工具（beets `modify --add`、mpd 收藏脚本）：提供显式的 `--favorite-search <查询>` 与 `--unfavorite-search <查询>`（可重复），按共享搜索语义（含 `-` 排除词项）匹配曲库曲目并批量加入/移出收藏歌单。

## What Changes

- `cmd/music-tui/cli_args.go`：新增可重复 `--favorite-search <query>` 与 `--unfavorite-search <query>`（`stringListFlag`），非空校验；与 `--favorite` / `--unfavorite` 同为收藏写模式不能同时使用（提示 `--favorite-search cannot be combined with --favorite`）；`--query` 不允许，`--dry-run` 允许；模式计数与冲突提示；帮助行。
- `cmd/music-tui/cli_favorites.go`：新增 `runFavoriteSearchMutation(st, add bool, queries []string, dryRun bool, stdout, stderr)`：对每条查询用 `matchLibraryTracks` 取匹配曲目（并集、去重、曲库顺序），加入时跳过已收藏曲目按 `AddTrackToPlaylist` 追加，移出时只移除已收藏曲目；输出 `Favorited <N> tracks` / `Unfavorited <N> tracks`（dry-run `Would favorite <N> tracks` / `Would unfavorite <N> tracks`，复用 `runFavoriteTracks` 的文案）。
- `cmd/music-tui/main.go`：分派；`cmd/music-tui/main_test.go` 旗标列表补两个旗标。
- 文档：README 命令行表格；CHANGELOG。

## Impact

- Affected specs: cli-launcher
- Affected code: cmd/music-tui/cli_args.go, cmd/music-tui/cli_favorites.go, cmd/music-tui/main.go, cmd/music-tui/main_test.go
