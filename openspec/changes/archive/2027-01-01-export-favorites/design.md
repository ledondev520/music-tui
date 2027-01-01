# 设计

- `cli_favorites.go`：`runListFavorites(st, outPath, query, sortBy string, limit int, absolute, csv, dryRun bool, stdout, stderr)` 委托 `runPlaylistTracks`（新增 `absolute` 参数，`writeM3U(trackExporter{label: "playlist", absolute: absolute}, ...)`）；`runListFavoritesJSON` 保持只读 stdout 语义，`--export-out` 存在时由 main 走 `runListFavorites` 的文本/文件分支。
- `cli_args.go`：`--export-out` 校验条件加入 `listFavoritesSet`；`--csv` 的 `hasTarget` 加入 `listFavoritesSet && hasOut`；`--absolute` 的 `m3uMode` 加入 `listFavoritesSet && strings.TrimSpace(*exportOut) != ""`；帮助文本 `--export-out` / `--csv` / `--absolute` / `--list-favorites` 行更新。
- `main.go`：`cli.listFavorites` 分派传入 `cli.exportOut, ... cli.absoluteExport, cli.csvExport, cli.dryRun`。

## 文档职责

- 行为契约：`openspec/specs/cli-launcher/spec.md`。
- 用户文档：`README.md` 命令行表。
- 变更记录：`CHANGELOG.md`。
