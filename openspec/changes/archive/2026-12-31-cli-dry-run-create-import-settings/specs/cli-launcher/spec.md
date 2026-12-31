## ADDED Requirements

### Requirement: 歌单新建与导入试运行

命令行 SHALL 接受 `--dry-run` 配合 `--create-playlist`、`--import-playlist`、`--import-all-playlists` 与 `--save-queue-playlist`：预览不创建或修改任何歌单，分别打印 `Would create playlist <唯一名>`（带 `--track` 时为 `Would create playlist <唯一名> (<N> tracks)`）、`Would import <N> tracks into <唯一名>`、`Would import <P> playlists (<N> tracks)`、`Would save <N> tracks to <唯一名>`，其中唯一名按真实执行的命名规则（含保留名 `favorites` 的 `(2)` 后缀族）解析。保留名、未知路径、不可读 M3U、非目录等运行期校验错误 SHALL 仍以 1 退出并输出可读错误且不写入。

#### Scenario: 预览新建歌单

- **WHEN** 已存在歌单 Road，用户运行 `--create-playlist Road --track /m/a.mp3 --dry-run`
- **THEN** 打印 `Would create playlist Road (2) (1 tracks)` 并退出 0，歌单列表不变

#### Scenario: 预览导入歌单

- **WHEN** M3U 含两首曲库曲目且用户运行 `--import-playlist q.m3u --dry-run`
- **THEN** 打印 `Would import 2 tracks into q` 且不创建歌单

#### Scenario: 预览保存队列与批量导入

- **WHEN** 队列含 2 首曲库曲目且用户运行 `--save-queue-playlist Saved --dry-run`，或目录含 2 个 M3U 文件时运行 `--import-all-playlists <dir> --dry-run`
- **THEN** 分别打印 `Would save 2 tracks to Saved` 与 `Would import 2 playlists (<N> tracks)`

#### Scenario: 校验错误保留

- **WHEN** 用户运行 `--create-playlist favorites --dry-run` 或 `--import-playlist /missing.m3u --dry-run`
- **THEN** 以 1 退出并输出可读错误且不写入

### Requirement: 设置与歌词偏移试运行

命令行 SHALL 接受 `--dry-run` 配合 `--set-setting <键>=<值>…` 与 `--lyrics-offset <路径> --offset-ms <毫秒>`：分别打印 `Would set <N> settings`（N 为去重后的键数）与 `Would set lyrics offset for <标题> to <带符号秒数>s` 并以 0 退出，不写入任何设置；未知路径等运行期校验 SHALL 仍以 1 退出且不写入。

#### Scenario: 预览写入设置

- **WHEN** 用户运行 `--set-setting volume=0.8 --set-setting volume=0.5 --set-setting a=1 --dry-run`
- **THEN** 打印 `Would set 2 settings` 且设置值不变

#### Scenario: 预览歌词偏移

- **WHEN** 曲库含路径 `/m/a.mp3`，用户运行 `--lyrics-offset /m/a.mp3 --offset-ms 1500 --dry-run`
- **THEN** 打印 `Would set lyrics offset for Alpha to +1.5s` 且不写入偏移

#### Scenario: 未知路径

- **WHEN** 用户运行 `--lyrics-offset /m/nope.mp3 --offset-ms 500 --dry-run`
- **THEN** 以 1 退出并输出可读错误
