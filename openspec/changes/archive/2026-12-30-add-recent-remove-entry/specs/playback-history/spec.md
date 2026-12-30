## ADDED Requirements

### Requirement: 逐条移除最近播放

最近播放浮层触发 `replay.remove` SHALL 从历史记录中移除光标选中的历史曲目：该曲目的历史行 SHALL 被持久化删除，其累计播放统计 SHALL 保持不变；浮层 SHALL 保持打开，光标 SHALL 夹紧到有效范围，过滤生效时过滤结果 SHALL 重算且操作作用于显示光标对应的真实历史曲目；状态栏 SHALL 显示包含曲目标题的本地化瞬态提示（2 秒自动清除）。历史为空或无有效光标时触发 SHALL 无操作；逐条移除 SHALL NOT 影响当前播放、播放队列与歌单。

#### Scenario: 移除选中历史曲目

- **WHEN** 最近播放浮层包含多首曲目，用户选中第二项触发 `replay.remove`
- **THEN** 该曲目从最近播放列表与持久化历史中移除
- **AND** 状态栏显示移除提示
- **AND** 浮层保持打开且光标夹紧

#### Scenario: 移除不影响累计统计

- **WHEN** 某曲目已被播放多次，用户在最近播放浮层对其触发 `replay.remove`
- **THEN** 该曲目从历史中移除
- **AND** 该曲目的累计播放次数保持不变

#### Scenario: 过滤态移除真实曲目

- **WHEN** 最近播放搜索过滤生效且光标指向某匹配行，用户触发 `replay.remove`
- **THEN** 被移除的是显示光标对应的真实历史曲目
- **AND** 过滤结果按最新历史重算

#### Scenario: 空历史无操作

- **WHEN** 最近播放历史为空时用户触发 `replay.remove`
- **THEN** 不报错且浮层保持空态

## MODIFIED Requirements

### Requirement: 最近播放浮层的入队与收藏

最近播放浮层 SHALL 允许对光标选中的历史曲目触发 `queue.append`、`queue.insert_next` 与 `library.like`：入队行为与曲目列表一致（`queue.append` 追加队尾、`queue.insert_next` 插到下一首；重复曲目显示已在队列提示；入队成功显示对应本地化瞬态提示）；`library.like` 切换该曲目在 Favorites 歌单中的成员状态并显示既有收藏反馈；这些动作 SHALL NOT 关闭浮层或移动浮层光标。历史为空时 footer SHALL 只保留关闭提示；历史非空时 footer SHALL 包含播放选中、入队、移除、清空与关闭提示（`library.like` 仍在该作用域可解析但不占 footer 槽位）。

#### Scenario: 历史曲目加入队尾

- **WHEN** 最近播放浮层打开、历史非空且用户对选中项触发 `queue.append`
- **THEN** 选中曲目被加入播放队列末尾
- **AND** 状态栏显示加入队尾提示
- **AND** 浮层保持打开

#### Scenario: 历史曲目插到下一首

- **WHEN** 用户对选中项触发 `queue.insert_next`
- **THEN** 选中曲目被插到队列最前
- **AND** 状态栏显示下一首播放提示

#### Scenario: 重复入队提示

- **WHEN** 选中曲目已在播放队列中且用户触发 `queue.append` 或 `queue.insert_next`
- **THEN** 队列保持不变
- **AND** 状态栏显示已在队列中的提示

#### Scenario: 收藏历史曲目

- **WHEN** 用户对选中项触发 `library.like`
- **THEN** 该曲目在 Favorites 歌单中的成员状态被切换
- **AND** 状态栏显示既有收藏反馈
- **AND** 浮层保持打开

#### Scenario: 缺失曲目不操作

- **WHEN** 历史中选中曲目已不在曲库且用户触发入队或收藏
- **THEN** 不修改队列与 Favorites
- **AND** 浮层保持打开

#### Scenario: 空历史不显示入队与收藏提示

- **WHEN** 最近播放浮层打开且历史为空
- **THEN** footer 只显示关闭提示
