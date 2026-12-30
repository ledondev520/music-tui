## ADDED Requirements

### Requirement: 分组视图整组入队与播放

分组视图（专辑 / 艺术家）选中一组时，触发 `library.queue_group_append` SHALL 把组内全部曲目按当前组内顺序追加到播放队列尾部；触发 `library.queue_group_play_next` SHALL 按同样顺序插到队首（整组在队首保持原顺序）；已在队列中的曲目 SHALL 跳过且不改变已有队列项顺序，全部已在队列时 SHALL 不改动队列并显示本地化提示。触发 `library.play_group` SHALL 进入该组曲目列表并从首项开始播放。组内无有效曲目时 SHALL 不修改队列或播放状态。

#### Scenario: 整组追加到队尾

- **WHEN** 专辑视图选中包含 3 首曲目的专辑且用户触发 `library.queue_group_append`
- **THEN** 队列尾部按专辑内顺序追加这 3 首曲目
- **AND** 状态栏显示包含数量与组名的本地化提示

#### Scenario: 整组下一首播放保持顺序

- **WHEN** 队列已有曲目时用户在艺术家视图对某位艺术家触发 `library.queue_group_play_next`
- **THEN** 该艺术家的曲目按原顺序插入队列最前，原有队列项顺序不变

#### Scenario: 跳过已在队列中的曲目

- **WHEN** 组内部分或全部曲目已在队列中时用户触发入队动作
- **THEN** 只加入尚未在队列中的曲目
- **AND** 全部已在队列中时队列不变并显示本地化提示

#### Scenario: 整组播放

- **WHEN** 专辑视图选中包含曲目 A、B 的专辑且用户触发 `library.play_group`
- **THEN** 进入该专辑的曲目列表并开始播放 A
- **AND** 当前播放列表为该专辑的曲目
