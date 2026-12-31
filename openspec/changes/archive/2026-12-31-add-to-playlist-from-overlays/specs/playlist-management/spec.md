## ADDED Requirements

### Requirement: 浮层曲目加入歌单

队列浮层、最近播放浮层与最常播放浮层中触发 `library.add_to_playlist` SHALL 以光标选中行（过滤生效时为显示行）对应的曲目为目标打开「添加到歌单」浮层：浮层导航、取消与新建流程与单曲加入一致；确认选择已有歌单时 SHALL 把该曲目追加到歌单末尾（已在歌单中则显示重复提示且不重复添加），选择新建歌单（`playlist.new` 并输入名称）SHALL 创建新歌单并加入该曲目。队列浮层选中条目在曲库中缺失时 SHALL 显示缺失曲目提示且不打开浮层；最近播放与最常播放浮层选中曲目不在曲库时触发 SHALL 无操作。取消浮层 SHALL NOT 修改任何歌单，加入歌单 SHALL NOT 改变队列顺序、播放状态或历史记录。

#### Scenario: 队列浮层加入选中条目

- **WHEN** 队列浮层光标位于某首仍在曲库的曲目且用户触发 `library.add_to_playlist`，在浮层选择歌单 Mix 回车
- **THEN** 该曲目追加到 Mix 末尾并显示加入提示

#### Scenario: 队列浮层缺失条目

- **WHEN** 队列浮层光标位于已从曲库缺失的条目且用户触发 `library.add_to_playlist`
- **THEN** 显示缺失曲目提示且不打开添加到歌单浮层

#### Scenario: 最近播放与最常播放浮层加入

- **WHEN** 最近播放或最常播放浮层光标位于某首曲目且用户触发 `library.add_to_playlist`
- **THEN** 打开以该曲目为目标的添加浮层，确认后追加到所选歌单，新建流程同样可用

#### Scenario: 取消不改歌单

- **WHEN** 用户在添加浮层按 Esc 取消
- **THEN** 浮层关闭且不修改任何歌单
