# Proposal: queue-playlist-from-list

## Why

用户想把整个歌单加入播放队列时，目前只能逐个进入歌单曲目层按 `I`，或打开歌单手动逐首加队尾。成熟播放器（foobar2000、MusicBee、Strawberry）在歌单列表上直接提供「追加到队列 / 下一首播放整张歌单」的快捷操作。本轮在歌单列表层级为光标选中的歌单（包括收藏歌单）新增整单入队动作。

## What Changes

- 新增动作：
  - `queue.playlist_append`（`I`，仅 `playlist.list`）：把光标选中歌单的全部有效曲目按顺序追加到播放队列尾部；
  - `queue.playlist_play_next`（`H`，仅 `playlist.list`）：把光标选中歌单的全部有效曲目按倒序插到队列头部（保持歌单顺序在队首连续出现）。
- 行为：只加入尚未在队列中的曲目，已在队列中的曲目跳过并保持队列已有顺序；歌单为空或没有有效曲目时状态栏显示空歌单提示；过滤态下作用于显示光标对应的真实歌单。每个入队批次完成后状态栏显示本地化反馈（全部已存在、加入了 N 首或加入了部分）；缺失的曲目不加入队列。
- 规格：`playlist-management` 新增「歌单列表整单入队」需求；`keybinding-system` 新增「歌单列表入队键位」需求。
- README 行与生成键位表、CHANGELOG。

### Non-Goals

- 不改变队列既有动作（`queue.append`/`queue.insert_next` 在曲目层的行为）。
- 不增加播放整张歌单的独立动作（`Enter` 仍打开歌单）。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `playlist-management`: 歌单列表整单入队。
- `keybinding-system`: `I`/`H` 在歌单列表解析为整单入队。
