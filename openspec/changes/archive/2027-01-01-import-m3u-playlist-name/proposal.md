# Proposal: import-m3u-playlist-name

## Why

`--import-all-playlists <dir>` 逐个导入目录中的 M3U 文件时，歌单名恒取自文件名（`library.M3UImportName`），批量恢复的播放列表只能用文件名命名，无法统一加前缀/后缀或覆盖导入时的统一命名策略。成熟应用在批量导入时通常提供命名模板（如导出归档来自不同设备/时期时的前缀）。单文件导入已有 `--import-name` 可自定义名称，批量导入缺少等价能力。

## What Changes

- `--import-all-playlists <目录>` 新增修饰旗标 `--import-name <模板>`：
  - 提供时每个导入的歌单名 SHALL 为模板把其中 `{name}` 替换为 M3U 文件基名（无 `{name}` 占位符时模板作为共同前缀，即 `<模板><文件基名>`；模板为空或仅空白时报错退出码 2）。
  - 与 `--import-playlist` 的 `--import-name` 语义分离：`--import-name` 现在可用于 `--import-playlist` 或 `--import-all-playlists`（两者互斥，不能同时提供）；只给 `--import-name` 而不给任一导入模式仍为参数错误。
  - 命名仍遵守唯一命名规则（重名自动追加 ` (2)` 等后缀、保留名 `favorites` 规避），`--dry-run` 预览显示解析后的唯一名。
- `library` 新增 `ExpandImportName(template, fileBase string) string`：替换 `{name}` 占位符并清理首尾空白，结果为空时回退 `fileBase`。

## Capabilities

- `cli-launcher`：更新「歌单批量导入命令行」与「歌单导入命令行」的 `--import-name` 说明。

## Non-Goals

- 不改变未提供 `--import-name` 时的默认命名。
- 不改变目录扫描顺序、错误处理或 `--dry-run` 文案格式。

## Impact

- `internal/library/m3u.go`、`cmd/music-tui/cli_args.go`、`cmd/music-tui/cli_playlist.go`、测试、README、CHANGELOG；规格 `cli-launcher`。
