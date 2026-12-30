# playback-queue Specification

## Purpose
定义临时播放队列的入队、消费顺序、面板操作与生命周期，让用户在不破坏当前播放列表的情况下临时插入想听的曲目。

## Requirements

### Requirement: 入队操作

选中曲目时，触发 `queue.insert_next` SHALL 将其插入当前曲目之后；触发 `queue.append` SHALL 追加到队尾；已存在于队列中的曲目再次入队 SHALL 被忽略。

#### Scenario: 下一首播放

- **WHEN** 用户选中曲目并触发 `queue.insert_next`
- **THEN** 该曲目成为队列首项
- **AND** 下一次切歌时首先播放它

#### Scenario: 重复入队

- **WHEN** 曲目已在队列中且用户再次触发 `queue.insert_next` 或 `queue.append`
- **THEN** 队列保持不变并提示已在队列中

### Requirement: 队列消费顺序

自然播完或触发 `playback.next` 时，若队列非空，SHALL 先播放队首并从队列移除；队列为空时 SHALL 按当前播放模式继续。消费导致队列缩短后，队列浮层光标 SHALL 被夹紧到当前队列范围，不出现越界光标或无高亮行。

#### Scenario: 队列优先

- **WHEN** 当前曲目结束且队列非空
- **THEN** 播放队首曲目
- **AND** 该曲目从队列移除

#### Scenario: 队列耗尽

- **WHEN** 当前曲目结束且队列为空
- **THEN** 按当前播放模式选择下一首

#### Scenario: 消费后光标夹紧

- **WHEN** 队列浮层光标位于末项且队列消费移除队首曲目
- **THEN** 光标夹紧到缩短后的队列末项
- **AND** 浮层始终高亮一个有效队列项

### Requirement: 队列面板

触发 `queue.open` SHALL 打开队列面板，显示顺序与当前位置；支持逐行移动、首尾跳转、按可见高度翻页、移除选中项、移动选中项、播放选中项与清空；触发 `queue.close` SHALL 关闭面板。重新打开队列面板 SHALL 夹紧光标到当前队列范围并保持选中项可见，SHALL NOT 重置已选中的队列项。触发 `queue.clear` 清空非空队列后 SHALL 在 5 秒内允许通过 `queue.undo_clear` 恢复清空前的完整队列顺序与光标，并显示本地化的清空提示与恢复/过期提示；超过 5 秒、期间队列已非空或队列被消费/播放后 SHALL 不再恢复并提示撤销已过期；没有撤销记录时触发 `queue.undo_clear` SHALL 不改动队列并提示无可撤销操作。

#### Scenario: 移除队列项

- **WHEN** 队列面板打开且用户触发 `queue.remove`
- **THEN** 选中项从队列移除，光标保持有效

#### Scenario: 清空队列

- **WHEN** 用户触发 `queue.clear`
- **THEN** 队列清空，当前播放不受影响

#### Scenario: 清空后撤销

- **WHEN** 队列面板打开且队列含多首曲目，用户触发 `queue.clear` 并在 5 秒内触发 `queue.undo_clear`
- **THEN** 队列恢复为清空前的完整顺序与光标位置
- **AND** 状态栏显示恢复提示

#### Scenario: 撤销超时或队列已变化

- **WHEN** 清空队列超过 5 秒后触发 `queue.undo_clear`，或清空后队列已重新入队了曲目，或在清空后触发了播放选中/队首消费
- **THEN** 队列保持当前状态不变
- **AND** 状态栏提示撤销已过期

#### Scenario: 无撤销记录

- **WHEN** 队列浮层打开且没有清空撤销记录时用户触发 `queue.undo_clear`
- **THEN** 队列保持不变并提示无可撤销操作

#### Scenario: 关闭面板

- **WHEN** 用户触发 `queue.close`
- **THEN** 面板关闭且队列内容保持不变

#### Scenario: 翻页

- **WHEN** 队列面板打开且用户触发 `nav.page_down` 或 `nav.page_up`
- **THEN** 光标按浮层可见高度向下或向上移动
- **AND** 光标始终限制在队列有效范围内并保持可见

#### Scenario: 重新打开队列保留光标

- **WHEN** 用户在队列面板选中第 2 项后关闭面板，再次触发 `queue.open`
- **THEN** 光标仍位于第 2 项
- **AND** 选中项在浮层可见范围内

#### Scenario: 队列缩短后打开夹紧光标

- **WHEN** 队列长度小于光标保存位置时用户触发 `queue.open`
- **THEN** 光标被夹紧到队列最后一项
- **AND** 不出现越界选中或空行高亮

#### Scenario: 移动队列项

- **WHEN** 队列面板打开且用户触发 `queue.move_down` 或 `queue.move_up`
- **THEN** 选中项与相邻项交换顺序，光标跟随该曲目移动
- **AND** 首项触发 `queue.move_up` 或末项触发 `queue.move_down` 时队列顺序不变

#### Scenario: 移动后关闭面板保留新顺序

- **WHEN** 用户在队列面板移动选中项后关闭面板并再次打开
- **THEN** 队列按移动后的顺序显示
- **AND** 光标仍位于被移动的曲目

#### Scenario: 播放选中队列项

- **WHEN** 队列面板打开且用户触发 `queue.play_selected`
- **THEN** 播放光标选中的曲目
- **AND** 该曲目与其之前的队列项从队列移除
- **AND** 面板关闭且光标夹紧到剩余队列范围

#### Scenario: 播放已缺失的队列项

- **WHEN** 光标选中的队列项已不在曲库中且用户触发 `queue.play_selected`
- **THEN** 不开始播放且队列保持不变
- **AND** 状态栏显示该曲目缺失的提示

### Requirement: 队列持久化与恢复

队列 SHALL 在切歌、切换 Tab、打开浮层时保留；退出应用时 SHALL 把剩余队列项保存到本地存储，下次启动时恢复并跳过已不在曲库中的曲目（保持原顺序与去重）；启动恢复 SHALL NOT 自动播放队列项，也不改变上次会话曲目；手动从曲库选曲 SHALL NOT 清空队列。

#### Scenario: 跨曲目保留

- **WHEN** 队列非空时用户手动播放另一首曲目
- **THEN** 队列内容保持不变

#### Scenario: 退出后恢复队列

- **WHEN** 用户向队列加入若干曲目后退出并重新启动应用
- **THEN** 队列按退出时的顺序恢复这些曲目
- **AND** 当前播放曲目与播放状态按既有会话恢复规则处理，不因恢复队列而自动播放

#### Scenario: 恢复时跳过缺失曲目

- **WHEN** 队列中包含已从曲库删除的曲目，用户退出后重新启动应用
- **THEN** 恢复后的队列只包含仍存在于曲库的曲目
- **AND** 剩余曲目顺序保持不变

#### Scenario: 空队列退出

- **WHEN** 用户清空队列后退出并重新启动应用
- **THEN** 队列为空

### Requirement: 队列浮层搜索

播放队列浮层 SHALL 支持 `/`（`library.search`）打开搜索输入框，按与本地曲库一致的搜索语义（大小写不敏感子串，支持 `s:`/`a:`/`t:`/`f:`/`g:`/`y:` 字段前缀）实时过滤队列显示行；过滤 SHALL 只隐藏不匹配的行，SHALL NOT 修改队列内容与顺序。过滤态下导航与队列操作 SHALL 作用于显示光标对应的真实队列项；`Enter` 播放选中项并关闭浮层且保留过滤，`Esc` 先取消输入或清除过滤再关闭浮层。过滤生效且输入关闭时头部 SHALL 显示查询词与 `library.clear_filter` 提示，无匹配时显示无结果空态与清除提示；队列变化后过滤结果 SHALL 重算并夹紧光标，清空队列 SHALL 同时清除过滤。无色终端 SHALL 输出纯文本。

#### Scenario: 过滤队列浮层

- **WHEN** 用户在队列浮层按 `/` 并输入查询词（例如 `a:kind`）
- **THEN** 浮层只显示按统一搜索语义匹配查询词（例如专辑名包含 `kind`）的队列项
- **AND** 队列内容与顺序保持不变

#### Scenario: 过滤态导航与操作

- **WHEN** 队列过滤器显示多个结果时用户导航并触发 `queue.move_down`、`queue.remove` 或 `queue.play_selected`
- **THEN** 操作作用于显示光标对应的真实队列项
- **AND** 过滤结果按最新队列重新计算且光标被夹紧到有效范围

#### Scenario: 取消与清除过滤

- **WHEN** 用户在队列搜索输入态按 `Esc`，或输入关闭后再次按 `Esc`
- **THEN** 第一次取消输入并清除过滤，第二次关闭浮层
- **AND** 过滤清除后完整队列重新显示

#### Scenario: 过滤 chip 与无结果空态

- **WHEN** 用户关闭搜索输入但过滤仍生效，或查询无匹配项
- **THEN** 头部显示查询词与清除提示，或无匹配时显示包含查询词的空态与清除提示

#### Scenario: 前缀搜索队列项

- **WHEN** 用户在队列浮层搜索输入 `g:jazz` 或 `y:1959`
- **THEN** 浮层只显示流派或年份匹配这些前缀的队列项
- **AND** 已在队列中的缺失曲目不匹配非空查询

#### Scenario: 清空队列清除过滤

- **WHEN** 队列过滤生效时用户触发 `queue.clear`
- **THEN** 队列与过滤同时清空

#### Scenario: 播放后保留过滤

- **WHEN** 用户在过滤结果中按 `Enter` 播放选中队列项
- **THEN** 浮层关闭
- **AND** 再次打开队列浮层时过滤仍生效直到用户清除

### Requirement: 队列保存为歌单

队列浮层触发 `queue.save_playlist` SHALL 把当前队列的全部真实曲目（过滤生效时也保存完整队列而非过滤子集）按队列顺序保存为一个新歌单：歌单名称使用本地化的默认队列名称（如 `Queue` / `队列`），若已存在同名歌单 SHALL 依次追加 ` (2)`、` (3)` 等数字后缀直到不重名；仅保存仍存在于曲库的曲目并保持原顺序，缺失曲目跳过。保存成功后状态栏 SHALL 显示包含曲目数与歌单名的本地化瞬态提示（2 秒自动清除），保存失败时显示本地化错误提示；保存 SHALL NOT 修改队列内容、队列过滤、光标或关闭浮层。队列为空时触发 SHALL 不创建歌单并提示队列为空状态信息。

#### Scenario: 保存队列为歌单

- **WHEN** 队列包含曲目 A、B、C，用户在队列浮层触发 `queue.save_playlist`
- **THEN** 创建名为 `Queue` 的新歌单，顺序包含 A、B、C
- **AND** 状态栏显示包含 3 与歌单名的成功提示
- **AND** 队列与浮层保持不变

#### Scenario: 重名后缀

- **WHEN** 歌单列表已存在 `Queue`，用户再次触发 `queue.save_playlist`
- **THEN** 新歌单命名为 `Queue (2)`

#### Scenario: 过滤态保存完整队列

- **WHEN** 队列过滤生效且只显示部分行，用户触发 `queue.save_playlist`
- **THEN** 新歌单包含完整队列的全部曲目并保持原顺序

#### Scenario: 空队列

- **WHEN** 队列为空时用户在队列浮层触发 `queue.save_playlist`
- **THEN** 不创建歌单并提示队列为空
