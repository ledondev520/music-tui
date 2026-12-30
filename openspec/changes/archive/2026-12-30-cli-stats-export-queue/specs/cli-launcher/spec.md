## ADDED Requirements

### Requirement: 曲库统计命令行

命令行 SHALL 支持 `-stats` / `--stats`：应用 SHALL 在打开本地数据库后向标准输出打印曲库统计：`Tracks: N`；`Total duration: H:MM:SS`（小时不补零，分钟与秒两位）；`Formats: <格式> <数量>[, ...]`（按格式名升序，缺失格式记为 `Unknown`，无曲目时为 `-`）；`Playlists: N`（不含内置收藏）；`Play history entries: N`。打印后退出 0，且 SHALL NOT 启动 TUI、初始化音频或修改任何数据。读取数据库失败时 SHALL 向标准错误输出可读错误并退出非 0。与任何其他一次性模式同时提供时 SHALL 作为参数错误退出非 0。帮助输出 SHALL 列出该选项。

#### Scenario: 输出曲库统计

- **WHEN** 曲库含 3 首曲目（两首 MP3、一首 FLAC，总时长 2 小时 2 分 3 秒）、1 个自建歌单与 2 条播放历史，用户运行 `music-tui --stats`
- **THEN** 标准输出依次包含 `Tracks: 3`、`Total duration: 2:02:03`、`Formats: FLAC 1, MP3 2`、`Playlists: 1`、`Play history entries: 2`
- **AND** 退出码为 0 且不启动 TUI

#### Scenario: 空曲库统计

- **WHEN** 曲库没有任何曲目
- **THEN** 输出 `Tracks: 0`、`Total duration: 0:00:00`、`Formats: -`
- **AND** 退出码为 0

#### Scenario: 与其他模式冲突

- **WHEN** 用户同时提供 `--stats` 与 `--list-playlists`
- **THEN** 标准错误输出参数错误并退出非 0

### Requirement: 队列导出命令行

命令行 SHALL 支持 `-export-queue <路径>` / `--export-queue <路径>`：应用 SHALL 在打开本地数据库后把持久化播放队列中仍存在于曲库的曲目按队列顺序写出扩展 M3U 文件（`#EXTM3U` 头与每首的 `#EXTINF` 行，复用歌单导出格式），缺失曲目跳过；向标准输出打印 `Exported N tracks to <路径>` 并退出 0。队列为空时 SHALL 写出仅含 `#EXTM3U` 头的文件、打印 `Exported 0 tracks to <路径>` 并退出 0。路径缺失或为空白、与任何其他一次性模式同时提供时 SHALL 作为参数错误输出可读提示并退出非 0；写出失败时 SHALL 向标准错误输出可读错误并退出非 0。该模式 SHALL NOT 启动 TUI、初始化音频或修改持久化队列。帮助输出 SHALL 列出该选项。

#### Scenario: 导出播放队列

- **WHEN** 持久化队列含曲目 A、B 且用户运行 `music-tui --export-queue /tmp/q.m3u`
- **THEN** `/tmp/q.m3u` 按队列顺序写出 A、B 的 M3U 内容
- **AND** 标准输出打印 `Exported 2 tracks to /tmp/q.m3u` 并退出 0

#### Scenario: 跳过缺失曲目与空队列

- **WHEN** 队列包含已从曲库删除的曲目 ID，或队列为空
- **THEN** 缺失曲目被跳过且摘要计数只含实际写出的曲目
- **AND** 空队列写出仅含 `#EXTM3U` 头的文件并退出 0

#### Scenario: 缺少路径或模式冲突

- **WHEN** 用户只提供 `--export-queue` 而不带路径，或同时提供 `--export-queue /tmp/q.m3u` 与 `--list-playlists`
- **THEN** 标准错误输出参数错误并退出非 0
