# playback-history Specification

## Purpose

定义最近播放历史的记录与展示：每次成功播放后持久化记录（按曲目去重置顶、上限 200 条、重扫清理孤儿），并通过最近播放浮层按最新在前顺序回看与重放曲目。

## Requirements

### Requirement: 播放历史记录

应用 SHALL 在曲目成功开始播放后记录一条播放历史；同一曲目再次播放 SHALL 只保留最近一次记录并移动到最前；历史记录总数 SHALL 限制为 200 条，超出时裁剪最旧的记录。播放失败的曲目 SHALL NOT 写入历史。曲库重扫删除曲目时 SHALL 清理指向已删除曲目的历史记录。

#### Scenario: 播放曲目记录历史

- **WHEN** 用户从任意列表成功播放曲目 A
- **THEN** 历史最前一项为曲目 A

#### Scenario: 重复播放去重置顶

- **WHEN** 历史中已有曲目 A 且位于第 3 项，用户再次播放曲目 A
- **THEN** 历史中只保留一条 A 且位于最前
- **AND** 历史总条数不增加

#### Scenario: 历史上限

- **WHEN** 用户依次播放超过 200 首不同曲目
- **THEN** 历史只保留最近 200 首
- **AND** 最旧的记录被裁剪

#### Scenario: 播放失败不记录

- **WHEN** 播放某曲目返回错误
- **THEN** 该曲目不写入历史

#### Scenario: 重扫清理孤儿历史

- **WHEN** 曲库重扫删除了某曲目
- **THEN** 指向该曲目的历史记录被清理
- **AND** 最近播放列表不显示已删除曲目

### Requirement: 最近播放浮层

应用 SHALL 提供最近播放浮层，按最近播放顺序（最新在前）显示曲目（序号 + 标题 · 艺术家）；支持逐行移动、首尾跳转、按可见高度翻页、`Enter` 播放选中曲目并关闭浮层、`Esc` 关闭浮层；浮层为模态，重新打开时刷新历史并夹紧光标。历史为空时 SHALL 显示本地化空态文案。浮层在无色终端（Ascii profile）SHALL 输出纯文本而不发射 SGR 转义序列。

#### Scenario: 打开最近播放

- **WHEN** 用户触发 `replay.open`
- **THEN** 最近播放浮层打开并显示历史曲目，最新播放的曲目位于首行

#### Scenario: 播放选中历史曲目

- **WHEN** 最近播放浮层打开且用户按 `Enter`
- **THEN** 播放光标选中的曲目
- **AND** 浮层关闭且该曲目移动到历史最前

#### Scenario: 关闭最近播放

- **WHEN** 用户触发 `replay.close`
- **THEN** 浮层关闭且当前播放不受影响

#### Scenario: 空历史

- **WHEN** 尚无播放历史时用户触发 `replay.open`
- **THEN** 浮层显示本地化空态文案

#### Scenario: 历史列表滚动与翻页

- **WHEN** 历史条数超过浮层可见行数且用户触发翻页或首尾跳转动作
- **THEN** 光标按可见高度或首尾移动，且选中项保持在可见范围内

### Requirement: 清空播放历史

最近播放浮层 SHALL 支持触发 `replay.clear` 清空全部播放历史记录；清空后浮层保持打开并显示本地化空态，状态栏显示本地化瞬态提示；清空 SHALL NOT 影响当前播放、播放队列或歌单内容。空历史时浮层 footer SHALL 只保留关闭提示，非空时 SHALL 包含播放选中、清空与关闭提示。清空后再次成功播放曲目 SHALL 重新写入历史。

#### Scenario: 清空历史

- **WHEN** 最近播放浮层打开且历史非空，用户触发 `replay.clear`
- **THEN** 播放历史被清空
- **AND** 浮层保持打开并显示空态文案
- **AND** 状态栏显示清空提示

#### Scenario: 空历史时清空为无操作

- **WHEN** 历史为空时用户触发 `replay.clear`
- **THEN** 不报错且浮层保持空态
- **AND** 不显示多余状态提示

#### Scenario: 清空不影响播放与歌单

- **WHEN** 当前正在播放曲目且用户清空历史
- **THEN** 当前曲目继续播放
- **AND** 播放队列与各歌单内容保持不变

#### Scenario: 清空后重新记录

- **WHEN** 清空历史后用户成功播放曲目 A
- **THEN** 最近播放列表只包含曲目 A

#### Scenario: 空历史 footer 仅关闭

- **WHEN** 最近播放浮层打开且历史为空
- **THEN** footer 只显示关闭提示
- **AND** 不显示播放选中与清空提示

### Requirement: 最近播放浮层的入队与收藏

最近播放浮层 SHALL 允许对光标选中的历史曲目触发 `queue.append`、`queue.insert_next` 与 `library.like`：入队行为与曲目列表一致（`queue.append` 追加队尾、`queue.insert_next` 插到下一首；重复曲目显示已在队列提示；入队成功显示对应本地化瞬态提示）；`library.like` 切换该曲目在 Favorites 歌单中的成员状态并显示既有收藏反馈；这些动作 SHALL NOT 关闭浮层或移动浮层光标。历史为空时 footer SHALL 只保留关闭提示；历史非空时 footer SHALL 包含播放选中、入队、收藏、清空与关闭提示。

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
