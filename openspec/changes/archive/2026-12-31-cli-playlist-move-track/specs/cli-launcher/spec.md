## ADDED Requirements

### Requirement: 歌单曲目移动命令行

命令行 SHALL 支持 `--move-playlist-track <歌单名> --track <路径> --to-position <n>`：把该歌单中路径匹配的曲目移动到 0 起始下标第 n 位（越界夹紧到 0 与末尾），打印 `Moved <标题> to position <1 起始位置>` 并以 0 退出；`--dry-run` 打印 `Would move <标题> to position <位置>` 且不改动顺序。歌单不存在、曲目不在曲库或不在歌单中 SHALL 以 1 退出并输出可读错误；缺少或多余 `--track`、缺少或负数 `--to-position`、空白歌单名或与其他一次性模式同用 SHALL 以 2 退出。

#### Scenario: 移动曲目到指定位置

- **WHEN** 歌单 Road 含曲目 a、b、c 且用户运行 `music-tui --move-playlist-track Road --track /m/c.mp3 --to-position 0`
- **THEN** 歌单顺序变为 c、a、b 并打印 `Moved Gamma to position 1` 且退出 0

#### Scenario: 干跑与越界夹紧

- **WHEN** 歌单顺序为 a、b、c 且用户运行 `--move-playlist-track Road --track /m/a.mp3 --to-position 99 --dry-run`
- **THEN** 打印 `Would move Alpha to position 3` 且歌单顺序保持 a、b、c

#### Scenario: 曲目不在歌单

- **WHEN** 曲库有曲目 `/m/x.mp3` 但不在歌单 Road 中，用户运行 `--move-playlist-track Road --track /m/x.mp3 --to-position 0`
- **THEN** 以 1 退出并输出可读错误且歌单不变

#### Scenario: 参数错误

- **WHEN** 用户传入 `--move-playlist-track Road --track /m/a.mp3`（缺 `--to-position`）、`--to-position -1`、两个 `--track` 或与 `--stats` 同用
- **THEN** 以 2 退出并输出可读错误
