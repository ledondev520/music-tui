## ADDED Requirements

### Requirement: 新建歌单预置曲目命令行

`--create-playlist <名称>` SHALL 支持配合可重复的 `--track <路径>`：先按 `--playlist-add` 相同规则解析并校验全部路径（任一路径空白、不受支持或不在曲库时退出 1 且不创建歌单），再以唯一命名规则创建歌单（重名追加 ` (2)`、` (3)` 等后缀；`favorites` 仍拒绝并以 1 退出），并把匹配曲目按参数顺序写入新歌单（重复路径对应的同一曲目只写入一次），向标准输出打印 `Created playlist <实际歌单名> (<N> tracks)` 并退出 0。不提供 `--track` 时行为与摘要 `Created playlist <实际歌单名>` 不变。名称为空白或与其他一次性模式（含 `--playlist-add` / `--playlist-remove`）同时提供时退出 2；`--track` 未配合 `--playlist-add`、`--playlist-remove` 或 `--create-playlist` 时退出 2。

#### Scenario: 新建歌单并写入曲目

- **WHEN** 曲库含 `/m/a.mp3` 与 `/m/b.mp3`，用户运行 `music-tui --create-playlist Road --track /m/a.mp3 --track /m/b.mp3`
- **THEN** 创建歌单 Road 并依次包含 a、b，标准输出打印 `Created playlist Road (2 tracks)` 并退出 0

#### Scenario: 重复路径与重名

- **WHEN** 用户运行 `--create-playlist Road --track /m/a.mp3 --track /m/a.mp3` 且已存在歌单 Road
- **THEN** 新歌单命名为 `Road (2)`，只包含一次 a，打印 `Created playlist Road (2) (1 tracks)` 并退出 0

#### Scenario: 未知路径与参数错误

- **WHEN** 用户运行 `--create-playlist Road --track /m/a.mp3 --track /m/missing.mp3`
- **THEN** 标准错误输出可读错误并退出 1，且不创建歌单 Road
- **WHEN** 用户单独传入 `--track /m/a.mp3`、或同时传入 `--create-playlist Road` 与 `--playlist-add Road --track /m/a.mp3`
- **THEN** 以 2 退出并输出可读错误
