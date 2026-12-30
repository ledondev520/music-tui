## MODIFIED Requirements

### Requirement: 播放模式

触发 `playback.mode` SHALL 在顺序、循环、单曲、随机四种模式间循环；顺序模式播放到列表末尾后 SHALL 停止；循环模式 SHALL 回到列表首项；单曲模式 SHALL 重复当前曲目；随机模式 SHALL 按随机顺序遍历并在一轮结束后重新洗牌；随机序列 SHALL 基于当前可见曲目列表，从歌单开始播放后 SHALL 按歌单曲目重建随机序列。每次切换后 SHALL 在状态栏显示当前模式名称的瞬态提示（2 秒自动清除，使用本地化文案）。

#### Scenario: 顺序到末尾停止

- **WHEN** 模式为顺序且当前曲目是列表最后一项
- **THEN** 播放结束并清除当前播放状态

#### Scenario: 循环首尾相接

- **WHEN** 模式为循环且当前曲目是列表最后一项并触发 `playback.next`
- **THEN** 播放列表第一项

#### Scenario: 单曲重复

- **WHEN** 模式为单曲且当前曲目结束
- **THEN** 重新播放当前曲目

#### Scenario: 随机洗牌

- **WHEN** 模式为随机且遍历完所有曲目
- **THEN** 重新打乱顺序后再继续

#### Scenario: 歌单播放后随机序列跟随歌单

- **WHEN** 模式为随机，用户先浏览 Local 曲库再选择从歌单开始播放，随后触发 `playback.next`
- **THEN** 下一首从该歌单的曲目中选择
- **AND** 不包含歌单之外的曲目

#### Scenario: 切换模式显示状态栏提示

- **WHEN** 用户触发 `playback.mode` 切换到新播放模式
- **THEN** 状态栏显示新模式名称的本地化瞬态提示
