# 设计

## 决策

- **分组与曲目顺序**：专辑组复用 `collectAlbumGroups` 的键（专辑艺术家回退艺术家，大小写不敏感 + 专辑名），组内曲目取该组曲库默认顺序成员；艺术家组复用 `collectArtistGroups` 的艺术家名（回退专辑艺术家），组内曲目为曲库里属于该艺术家的曲目（默认顺序）。默认导出顺序与 `--list-albums` / `--list-artists` 一致，`--sort-by` 使用同一套分组排序函数，因此导出文件名与列表顺序可互相印证。
- **文件命名**：沿用 TUI 分组导出：专辑 `<艺术家> - <专辑>`，艺术家 `<艺术家>`，经 `library.SanitizeFilename` 处理；空专辑名使用 `Unknown Album`（CLI 固定英文标签，与 `cliTrackArtist` 一致不含本地化）；已存在同名文件追加 `-2`、`-3`（复用 `uniqueCLIExportPath`）。`--csv` 时扩展名为 `.csv` 并写出共享 CSV 格式。
- **修饰旗标**：`--export-dir` 从仅限 `--export-all-playlists` 放宽为允许三个批量导出模式；`--absolute`、`--csv`、`--dry-run`、`--query`、`--sort-by`、`--limit` 的允许列表与列表模式对齐。`--dry-run` 不创建文件与目录，只打印计数。

## 备选方案

- 每个分组写一个单文件 M3U 合并导出：不便于迁移到按专辑分目录的播放器，放弃。
- 用 `--list-albums-json` 管道加 shell 循环：用户需要自行拼路径与转义，体验差，放弃。

## 文档职责

- 行为契约：`openspec/specs/cli-launcher/spec.md`。
- 用户文档：`README.md` 命令行旗标表（`--export-albums` / `--export-artists` / `--export-dir`）。
- 变更记录：`CHANGELOG.md`。
