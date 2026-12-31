## ADDED Requirements

### Requirement: 歌单批量导出命令行

命令行 SHALL 支持 `-export-all-playlists` / `--export-all-playlists` 与可选的 `-export-dir <目录>` / `--export-dir <目录>`：把每个歌单分别写出为扩展 M3U 文件到指定目录（未指定时为数据目录 `exports`），文件名由安全化歌单名加 `.m3u` 构成（收藏歌单为 `Favorites.m3u`），已存在同名文件时 SHALL NOT 覆盖而追加 `-2`、`-3`… 后缀。完成后向标准输出打印 `Exported N playlists to <目录>` 并退出 0；无歌单时打印 `Exported 0 playlists to <目录>`。`--export-dir` 只允许配合 `--export-all-playlists` 且值非空，`--export-all-playlists` 与其它一次性模式同时提供时 SHALL 作为参数错误退出非 0。该模式 SHALL NOT 启动 TUI、初始化音频或修改任何数据；读写失败时输出可读错误并退出非 0。

#### Scenario: 导出全部歌单

- **WHEN** 数据库包含收藏、Road（2 首）与 Late Night（1 首）三个歌单，用户运行 `music-tui --export-all-playlists --export-dir /tmp/out`
- **THEN** `/tmp/out` 生成 `Favorites.m3u`、`Road.m3u`、`Late Night.m3u`，标准输出打印 `Exported 3 playlists to /tmp/out` 并退出 0

#### Scenario: 已存在文件不覆盖

- **WHEN** 目标目录已存在 `Road.m3u`，用户再次导出全部歌单
- **THEN** 新文件写为 `Road-2.m3u`，原有 `Road.m3u` 保持不变

#### Scenario: 空数据库导出

- **WHEN** 数据库中没有任何歌单，用户运行 `--export-all-playlists --export-dir /tmp/out`
- **THEN** 标准输出打印 `Exported 0 playlists to /tmp/out` 并退出 0

#### Scenario: 参数错误与冲突

- **WHEN** 用户只提供 `--export-dir /tmp/out` 而无 `--export-all-playlists`，或同时提供 `--export-all-playlists` 与 `--stats`
- **THEN** 标准错误输出参数错误并退出非 0
