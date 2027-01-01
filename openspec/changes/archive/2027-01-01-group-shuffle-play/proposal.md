# Proposal: group-shuffle-play

## Why

歌单列表层已经用 `S` 随机顺序播放整张歌单（`playlist.shuffle_play`），但专辑/艺术家分组视图只有 `P` 从头播放整组（`library.play_group`），想随机听一张专辑或一位艺术家的曲库目前只能先整组入队或整组播放再切播放模式。成熟播放器在专辑/艺术家页都提供「Random Play / Shuffle Play」入口，因此为分组视图补上 `S` 整组随机播放。

## What Changes

- 分组视图（`group` 作用域，专辑/艺术家/下钻）把 `S` 绑定到新动作 `library.shuffle_play_group`：进入该组曲目列表，用与 `playlist.shuffle_play` 相同的可注入随机源（`playlistShuffleRand`）打乱组内曲目顺序，从头播放打乱后的第一首；当前播放列表变为该组的打乱顺序且随机序列失效；不修改曲库、歌单或分组顺序。
- 组内无有效曲目时 SHALL 无操作并保持当前播放不变。
- 帮助浮层与 README 生成键位表列出该绑定；`S` 在本地曲目层、歌单曲目层、队列浮层、歌单列表解析保持不变。

## Capabilities

- `library-browsing`: 新增「分组视图整组随机播放」需求。
- `keybinding-system`: 新增「分组视图随机播放键位」需求。

## Impact

- 代码：`internal/tui/keymap.go`（新 ActionID 与绑定）、`groups.go`（`actionGroupShufflePlay` 处理器）、`actions_playlist.go` 或 `groups.go` 的 helper、i18n 文案键（EN/ZH）、README 功能表。
- 规格：`openspec/specs/library-browsing/spec.md`、`openspec/specs/keybinding-system/spec.md`。
- 不受影响：`library.play_group`（`P`）行为、歌单整单随机播放、CLI。

## Non-Goals

- 不修改 `playlistShuffleRand` 的随机语义。
- 不为分组视图新增其他未要求键位。
