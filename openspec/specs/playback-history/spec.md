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

应用 SHALL 提供最近播放浮层，按最近播放顺序（最新在前）显示曲目（序号 + 标题 · 艺术家）；支持逐行移动、首尾跳转、按可见高度翻页、`Enter` 播放选中曲目并关闭浮层、`Esc` 关闭浮层；浮层为模态，重新打开时刷新历史并夹紧光标。历史为空时 SHALL 显示本地化空态文案。浮层 SHALL 在每行右侧显示该曲目的相对播放时间（刚刚、分钟前、小时前、昨天、天前或具体日期），时间列右对齐且不覆盖标题；无播放时间记录时不显示时间。浮层在无色终端（Ascii profile）SHALL 输出纯文本而不发射 SGR 转义序列。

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

#### Scenario: 显示相对播放时间

- **WHEN** 最近播放浮层打开且历史条目带有播放时间戳
- **THEN** 每行右侧按当前界面语言显示相对播放时间
- **AND** 时间列在浮层内容宽度内右对齐

#### Scenario: 无时间戳不显示时间

- **WHEN** 历史条目没有播放时间记录
- **THEN** 该行不显示时间列且标题保持完整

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

### Requirement: 曲目播放统计

应用 SHALL 为每首成功播放的曲目累计播放次数并记录最近播放时间；统计 SHALL 在成功播放后持久化、跨重启保留；播放失败 SHALL NOT 影响统计。清空播放历史 SHALL NOT 清除累计播放统计；曲库重扫删除曲目时 SHALL 清理该曲目的统计记录。

#### Scenario: 累计播放次数

- **WHEN** 用户先后两次成功播放曲目 A 与曲目 B 各一次
- **THEN** 曲目 A 与曲目 B 的播放次数均为 1
- **AND** 再次播放曲目 A 后曲目 A 的播放次数变为 2

#### Scenario: 最近播放时间

- **WHEN** 用户成功播放曲目 A
- **THEN** 曲目 A 的最近播放时间为该次播放时间

#### Scenario: 清空历史保留统计

- **WHEN** 曲目 A 已播放若干次后用户清空播放历史
- **THEN** 最近播放列表为空
- **AND** 曲目 A 的累计播放次数与最近播放时间保持不变

#### Scenario: 重扫清理统计

- **WHEN** 曲库重扫删除了曲目 A
- **THEN** 曲目 A 的统计记录被清理

### Requirement: 最近播放浮层搜索

最近播放浮层 SHALL 支持 `/`（`library.search`）打开搜索输入框，按与本地曲库一致的搜索语义（大小写不敏感子串，支持 `s:`/`a:`/`t:`/`f:`/`g:`/`y:` 字段前缀）实时过滤显示行；过滤 SHALL 只隐藏不匹配的行，SHALL NOT 修改历史记录、播放统计或正在播放的曲目。过滤态下导航与操作 SHALL 作用于显示光标对应的真实历史曲目；`Enter` 播放并关闭浮层且保留过滤，`Esc` 先取消输入或清除过滤再关闭浮层。过滤生效且输入关闭时头部 SHALL 显示查询词与 `library.clear_filter` 提示，无匹配时显示无结果空态与清除提示；历史刷新后过滤结果 SHALL 重算并夹紧光标，清空历史 SHALL 同时清除过滤。无色终端 SHALL 输出纯文本。

#### Scenario: 过滤最近播放

- **WHEN** 用户在最近播放浮层按 `/` 并输入查询词（例如 `a:kind`）
- **THEN** 浮层只显示按统一搜索语义匹配查询词（例如专辑名包含 `kind`）的历史曲目
- **AND** 历史记录与播放统计保持不变

#### Scenario: 过滤态操作真实曲目

- **WHEN** 最近播放浮层过滤生效且用户对显示光标所在行触发 `replay.play_selected`、`queue.append` 或 `library.like`
- **THEN** 操作作用于显示光标对应的真实历史曲目
- **AND** 入队与收藏不关闭浮层

#### Scenario: 取消与清除过滤

- **WHEN** 用户在最近播放搜索输入态按 `Esc`，或输入关闭后再次按 `Esc`
- **THEN** 第一次取消输入并清除过滤，第二次关闭浮层
- **AND** 过滤清除后完整历史重新显示

#### Scenario: 过滤 chip 与无结果空态

- **WHEN** 用户关闭搜索输入但过滤仍生效，或查询无匹配项
- **THEN** 头部显示查询词与清除提示，或无匹配时显示包含查询词的空态与清除提示

#### Scenario: 前缀搜索历史

- **WHEN** 用户在最近播放浮层搜索输入 `s:miles` 或 `a:kind`
- **THEN** 浮层只显示按对应字段前缀匹配的历史曲目

#### Scenario: 清空历史清除过滤

- **WHEN** 最近播放过滤生效时用户触发 `replay.clear`
- **THEN** 历史与过滤同时清空
- **AND** 浮层显示空态

#### Scenario: 重新打开保留过滤

- **WHEN** 用户关闭最近播放浮层后再次触发 `replay.open`
- **THEN** 过滤仍按之前查询生效直到用户清除
- **AND** 历史刷新后过滤结果按最新历史重算

### Requirement: 最常播放浮层

应用 SHALL 提供最常播放浮层：触发 `library.top_played` SHALL 打开浮层并异步加载累计播放统计，按累计播放次数降序（次数相同按最近播放时间降序）显示仍存在于曲库中的曲目及其播放次数；无记录时显示本地化空态。浮层 SHALL 支持导航、`Enter`（`top_played.play_selected`）播放选中曲目并关闭、`queue.append` / `queue.insert_next` 入队、`library.like` 收藏、`top_played.clear` 清空播放统计（浮层保持打开，不影响当前播放、队列与歌单）与 `top_played.close` 关闭；统计为空时 footer 只保留关闭提示。

#### Scenario: 打开最常播放浮层

- **WHEN** 已有播放统计时用户触发 `library.top_played`
- **THEN** 浮层按播放次数降序显示曲目与次数
- **AND** 光标位于首行

#### Scenario: 播放选中曲目

- **WHEN** 最常播放浮层打开且用户按 `Enter`
- **THEN** 播放光标选中的曲目
- **AND** 浮层关闭

#### Scenario: 清空统计

- **WHEN** 浮层非空且用户触发 `top_played.clear`
- **THEN** 全部播放统计被清除且浮层显示空态
- **AND** 状态栏显示清空提示

#### Scenario: 入队与收藏

- **WHEN** 用户在浮层对光标曲目触发 `queue.append`、`queue.insert_next` 或 `library.like`
- **THEN** 曲目被加入队列或切换收藏状态
- **AND** 浮层保持打开且光标不变

#### Scenario: 空态与无色终端

- **WHEN** 没有任何播放统计，或以 Ascii profile 渲染
- **THEN** 浮层显示本地化空态文案
- **AND** 输出不包含 SGR 转义序列

### Requirement: 最常播放浮层搜索

最常播放浮层 SHALL 支持 `/`（`library.search`）打开搜索输入框，使用与本地曲库一致的统一搜索语义（含 `s:`/`a:`/`t:`/`f:`/`g:`/`y:` 前缀）实时过滤显示行；过滤只隐藏不匹配行，不修改播放统计。过滤态下导航与操作 SHALL 作用于显示行对应的真实条目；`Esc` 在输入态取消并清除过滤，输入关闭且过滤生效时先清除过滤再关闭浮层。过滤生效且输入关闭时头部 SHALL 显示查询词与 `library.clear_filter` 提示；无匹配时显示包含查询词的空态与清除提示；统计刷新后过滤结果 SHALL 重算并夹紧光标；清空统计 SHALL 同时清除过滤。

#### Scenario: 搜索过滤

- **WHEN** 用户在浮层按 `/` 并输入带前缀的查询（如 `a:`）
- **THEN** 浮层按统一搜索语义只显示匹配的统计行
- **AND** 光标与操作作用于显示行对应的真实条目

#### Scenario: 过滤 chip 与清除

- **WHEN** 用户关闭搜索输入但过滤仍生效，按 `Esc`
- **THEN** 头部显示查询词与清除提示
- **AND** 按 `Esc` 先清除过滤，再次按 `Esc` 关闭浮层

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

### Requirement: 撤销历史清空与移除

最近播放浮层中触发 `replay.clear` 或 `replay.remove` 后 5 秒内，触发 `replay.undo` SHALL 恢复操作前的历史：清空撤销 SHALL 恢复全部条目及其原始播放时间；移除撤销 SHALL 把该条目放回原位置并恢复原始播放时间；排序与相对时间显示 SHALL 与操作前一致，状态栏显示本地化恢复提示。超过 5 秒、无撤销记录、或撤销前历史已被其他操作改变时 SHALL 不写库并显示本地化撤销已过期提示。累计播放统计 SHALL 不受影响。再次清空或移除以及成功播放新曲目会覆盖或失效旧撤销记录。

#### Scenario: 清空后撤销

- **WHEN** 最近播放浮层非空时用户触发 `replay.clear` 并在 5 秒内触发 `replay.undo`
- **THEN** 浮层恢复操作前的全部条目与顺序
- **AND** 各条目的相对播放时间与清空前一致
- **AND** 状态栏显示恢复提示

#### Scenario: 移除后撤销原位

- **WHEN** 用户触发 `replay.remove` 移除第 2 行并在 5 秒内触发 `replay.undo`
- **THEN** 该曲目回到第 2 行且原始播放时间恢复
- **AND** 累计播放次数不变

#### Scenario: 超时或无记录

- **WHEN** 超过 5 秒或没有撤销记录时用户触发 `replay.undo`
- **THEN** 历史保持不变且状态栏提示撤销已过期

#### Scenario: 新播放使撤销失效

- **WHEN** 清空历史后成功播放一首新曲目，随后触发 `replay.undo`
- **THEN** 历史保持不变且状态栏提示撤销已过期

### Requirement: 撤销清空播放统计

最常播放浮层中触发 `top_played.clear` 后 5 秒内，触发 `top_played.undo_clear` SHALL 恢复清空前的全部累计播放统计（曲目、播放次数与最近播放时间）并持久化，顺序与光标位置 SHALL 与清空前一致，状态栏显示本地化恢复提示。超过 5 秒、没有撤销记录或撤销前统计已被改动（例如出现新的播放记录）时 SHALL 不写库并显示本地化撤销已过期提示。撤销清空 SHALL NOT 修改播放历史；再次清空统计会覆盖旧撤销记录。

#### Scenario: 清空后撤销

- **WHEN** 最常播放浮层非空时用户触发 `top_played.clear` 并在 5 秒内触发 `top_played.undo_clear`
- **THEN** 浮层恢复清空前的全部条目、播放次数与最近播放时间
- **AND** 状态栏显示恢复提示
- **AND** 重启或重新加载后统计仍存在

#### Scenario: 超时或无记录

- **WHEN** 超过 5 秒或没有撤销记录时用户触发 `top_played.undo_clear`
- **THEN** 统计保持不变且状态栏提示撤销已过期

#### Scenario: 新播放使撤销失效

- **WHEN** 清空统计后又产生了新的播放记录，随后触发 `top_played.undo_clear`
- **THEN** 新统计保持不变且状态栏提示撤销已过期
