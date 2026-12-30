# Proposal: play-playlist-from-list

## Why

用户在歌单列表层级若要播放某个歌单，必须先进入歌单曲目层再按 Enter 播放光标曲目；想从头播放整张歌单要从歌单列表层进入再回顶层。成熟的播放器（foobar2000、MusicBee、Strawberry）都允许在歌单列表直接「播放整张歌单」。本轮在歌单列表层级新增整单播放动作，并复用刚加入的整单入队动作保持快捷键风格一致。

## What Changes

- 新增动作 `playlist.play`（`P`，仅 `playlist.list`）：把光标选中歌单（含收藏歌单）的全部有效曲目作为当前播放列表并从头开始播放；等价于进入歌单后从首项播放，但无需切换层级：`filteredIdxs` 替换为该歌单曲目顺序、光标定位到首项、`shuffleIDs` 失效、随后发起播放首项的 `tea.Cmd`。
- 行为：歌单为空或没有有效曲目时状态栏显示本地化空歌单提示且不改变当前播放；过滤生效时作用于显示光标对应的真实歌单；播放时若歌单曲目有缺失曲目被跳过，状态栏沿用既有 `playlist_tracks_missing` 提示逻辑（与 `playlistPlayMsg` 一致）。
- 规格：`playlist-management` 新增「歌单列表整单播放」需求；`keybinding-system` 新增「歌单列表播放键位」需求。
- README、生成键位表、CHANGELOG。

### Non-Goals

- 不改变 `playlist.open`（Enter）进入歌单层级的行为。
- 不新增随机播放整单的独立动作（`S` 随机重排已在歌单曲目层）。
- 不修改版本号。

## Capabilities

### Modified Capabilities

- `playlist-management`: 歌单列表整单播放。
- `keybinding-system`: `P` 在歌单列表解析为 `playlist.play`。
