# Proposal: 命令行输出已保存的会话状态

## Why

应用退出时把上次播放曲目、位置、音量、播放模式、Lo-Fi 档位、8-bit 选项与队列保存在 `settings` 表中，启动时据此恢复。排查“为什么重启后没恢复播放位置/音量”时需要查看 `last_track_id`、`last_position_ms`、`was_playing`、`volume` 等键并对回曲库曲目名；目前只能用 `--get-setting` 逐个查询。新增只读的会话摘要命令可直接展示解析后的会话状态（含曲目标题与位置的人类可读形式）。

## What Changes

- 新增 `--session`（文本）：打印 `Last track: <艺术家 - 标题> (<path>)`（无曲目或曲目已不在曲库时打印 `Last track: -`）、`Position: H:MM:SS`（`formatTotalDuration`）、`Was playing: yes|no`、`Volume: 1.0`（负值哨兵显示 `-`）、`Play mode: <0-4>`、`Lo-fi: <0-7>`、`Chip options: <值或->`、`Queue: N tracks`（持久化队列条目数），退出 0。
- 新增 `--session-json`：输出 JSON 对象 `{last_track_id, last_track: {id, artist, title, path} | null, position_ms, was_playing, volume: number|null, play_mode, retro_idx, chip8_options, queue_count}`，退出 0。
- 两者只读，与其他一次性模式互斥（退出 2）；帮助（History & stats 组）与 README 更新。

## Capabilities

- `cli-launcher`: 新增会话状态命令行要求。

## Impact

- 受影响代码：`cmd/music-tui/main.go`、`cmd/music-tui/main_test.go`、`README.md`。

## Non-Goals

- 不修改会话或写入任何设置。
- 不解析歌单层级、Tab、光标等界面状态（仅播放相关会话字段）。
