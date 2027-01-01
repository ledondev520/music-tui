## ADDED Requirements

### Requirement: 歌单批量导入命名模板

命令行 SHALL 允许 `--import-all-playlists <目录>` 配合可选的 `--import-name <模板>`：提供时每个导入歌单的名称 SHALL 取模板（其中 `{name}` 占位符替换为 M3U 文件基名；模板不含 `{name}` 时作为文件名前缀，即 `<模板><文件基名>`；展开后为空时回退文件基名），仍然遵守重名自动追加数字后缀与保留名 `favorites` 规避；`--dry-run` 的计数预览口径不变。`--import-name` 空白、或未与 `--import-playlist` / `--import-all-playlists` 同用时 SHALL 以退出码 2 退出；未提供模板时批量导入保持既有的文件基名命名。

#### Scenario: 命名模板占位符

- **WHEN** 目录中有 `Road.m3u` 与 `Late Night.m3u`，用户运行 `music-tui --import-all-playlists /tmp/backup --import-name "Backup: {name}"`
- **THEN** 创建歌单 `Backup: Road` 与 `Backup: Late Night`

#### Scenario: 无占位符作为前缀

- **WHEN** 用户运行 `music-tui --import-all-playlists /tmp/backup --import-name "B - "`
- **THEN** 创建歌单 `B - Road` 与 `B - Late Night`

#### Scenario: 模板重名与错误

- **WHEN** 模板展开后的名称已存在，例如再次运行 `--import-name "B - "` 且歌单 `B - Road` 已存在
- **THEN** 新歌单命名为 `B - Road (2)`，原有歌单保持不变
- **WHEN** 用户运行 `--import-all-playlists /tmp/backup --import-name "  "` 或只传入 `--import-name x` 而不带导入模式
- **THEN** 以退出码 2 退出并输出可读错误
