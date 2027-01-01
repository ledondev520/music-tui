## ADDED Requirements

### Requirement: 分组视图整组随机播放

分组视图（专辑 / 艺术家）选中分组时触发 `library.shuffle_play_group`（`S`）SHALL 进入该组曲目列表，用与歌单整单随机播放相同的可注入随机源打乱组内曲目顺序并从打乱后的首项开始播放；当前播放列表 SHALL 变为该组的打乱顺序，既有随机序列 SHALL 失效，且 SHALL NOT 修改曲库、歌单或分组顺序。组内无有效曲目时 SHALL 无操作并保持当前播放不变。

#### Scenario: 整组随机播放

- **WHEN** 专辑视图选中包含曲目 A、B、C 的专辑且用户触发 `library.shuffle_play_group`
- **THEN** 进入该专辑的曲目列表，播放列表为 A、B、C 的打乱顺序，并从打乱后的第一首开始播放

#### Scenario: 空组无操作

- **WHEN** 选中分组内没有仍存在于曲库的曲目且用户触发 `library.shuffle_play_group`
- **THEN** 当前播放状态不变
