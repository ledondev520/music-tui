# playlist-management Specification

## Purpose
定义歌单的整理能力：顺序调整、移除撤销、创建入口与计数一致性，使歌单从“能存歌”变成“能维护”。所有整理操作即时持久化，避免重进页面后状态丢失。

## Requirements

### Requirement: 歌单内顺序调整

歌单曲目层级中，触发 `playlist.move_down` / `playlist.move_up` SHALL 将选中曲目下移 / 上移一位并立即持久化；首项上移与末项下移 SHALL 无效果。

#### Scenario: 上移

- **WHEN** 用户在歌单曲目列表触发 `playlist.move_up`
- **THEN** 选中曲目与其前一项交换位置
- **AND** 重启应用后顺序保持

#### Scenario: 边界

- **WHEN** 选中首项并触发 `playlist.move_up`
- **THEN** 顺序不变且不报错

### Requirement: 撤销移除

触发 `playlist.remove_track` 移除曲目后，5 秒内触发 `playlist.undo` SHALL 将最近移除的曲目恢复到原显示位置；即使歌单此前多次移除留下位置空洞，恢复后的顺序 SHALL 与原顺序一致，且歌单位置序列连续。撤销记录 SHALL 按来源歌单隔离：当前打开的歌单不是移除发生时的歌单时，`playlist.undo` SHALL NOT 修改任何歌单，并提示撤销已过期。

#### Scenario: 撤销

- **WHEN** 用户移除一首曲目并在 5 秒内触发 `playlist.undo`
- **THEN** 该曲目回到原位置并显示恢复提示

#### Scenario: 多次移除后撤销原位

- **WHEN** 歌单为 A、B、C，先移除 A，再移除 C，然后在 5 秒内撤销 C
- **THEN** 歌单顺序为 B、C
- **AND** 各曲目 position 连续为 0、1

#### Scenario: 超时

- **WHEN** 超过 5 秒后触发 `playlist.undo`
- **THEN** 不再恢复并提示撤销已过期

#### Scenario: 跨歌单撤销不生效

- **WHEN** 用户在歌单 1 移除曲目后 5 秒内打开歌单 2 并按 `playlist.undo`
- **THEN** 歌单 1 与歌单 2 内容均不变
- **AND** 不发出恢复命令并提示撤销已过期

### Requirement: 从选择浮层新建歌单

「添加到歌单」浮层中触发 `playlist.new` SHALL 进入新建流程，创建后自动把当前曲目加入新歌单。

#### Scenario: 新建并加入

- **WHEN** 用户在浮层触发 `playlist.new` 并输入名称回车
- **THEN** 新歌单创建
- **AND** 当前曲目被加入该歌单
- **AND** 浮层关闭并显示成功提示

### Requirement: 歌单计数一致性

歌单列表显示的曲目数量 SHALL 在列表加载时一次性获取；任何增删 SHALL 在不重新进入页面的情况下更新。

#### Scenario: 增删后计数

- **WHEN** 用户向当前歌单添加或移除曲目后返回列表
- **THEN** 该歌单计数立即反映新值

### Requirement: 重复添加处理

向歌单添加已存在的曲目 SHALL 不产生重复项，并提示该曲目已在歌单中。

#### Scenario: 重复添加

- **WHEN** 用户把已在歌单中的曲目再次加入
- **THEN** 歌单内容不变并显示已在歌单中的提示

### Requirement: 歌单重命名

触发 `playlist.rename` SHALL 让选中的歌单进入重命名输入态；旧重命名键 `r` SHALL NOT 触发重命名。

#### Scenario: 重命名歌单

- **WHEN** 用户在歌单列表层选中歌单并触发 `playlist.rename`
- **THEN** 进入重命名输入态且原名称可编辑
- **AND** 提交后列表显示新名称

#### Scenario: 旧键不再重命名

- **WHEN** 用户在歌单列表层按 `r`
- **THEN** 不进入重命名输入态
- **AND** 歌单名称保持不变

#### Scenario: 输入期间列表变化

- **WHEN** 用户在歌单 A 上触发 `playlist.rename` 进入输入态并输入新名称，期间歌单列表刷新使光标指向歌单 B，随后提交
- **THEN** 被重命名的是歌单 A 而不是歌单 B

### Requirement: 喜欢操作目标一致

触发 `library.like` SHALL 作用于当前光标选中的曲目；SHALL NOT 因 scope 不同而改作用于正在播放的曲目。歌单列表层选中对象是歌单而非曲目，该 scope SHALL NOT 绑定 `library.like`。

#### Scenario: 歌单列表层不绑定喜欢动作

- **WHEN** 用户在歌单列表层按 `L`
- **THEN** 喜欢状态不变
- **AND** `L` 不出现在该页面的键位提示中

### Requirement: 追加位置唯一性

向歌单添加新曲目 SHALL 追加到当前歌单末尾；歌单中存在因移除而产生的位置空洞时，追加 SHALL NOT 复用已有位置或导致歌单顺序不稳定。

#### Scenario: 移除首项后追加

- **WHEN** 歌单包含 A、B、C 三项，移除 A 后追加 D
- **THEN** 歌单顺序为 B、C、D
- **AND** 三项的 position 互不相同

#### Scenario: 移除中间项后追加

- **WHEN** 歌单包含 A、B、C 三项，移除 B 后追加 D
- **THEN** 歌单顺序为 A、C、D
- **AND** 重进歌单后顺序保持

### Requirement: 孤儿引用清理与计数口径

歌单列表与单歌单计数 SHALL 只统计当前曲库中仍存在的曲目，与歌单曲目列表口径一致；曲库同步 prune 消失曲目时 SHALL 同步清理指向它们的歌单引用。

#### Scenario: 曲目移出曲库后的计数

- **WHEN** 歌单中包含 2 首曲目且其中 1 首从曲库删除并重新同步
- **THEN** 歌单计数显示为 1
- **AND** 歌单曲目列表只显示剩余的 1 首

#### Scenario: 孤儿引用不残留

- **WHEN** 曲库同步清理了已删除的曲目文件
- **THEN** 歌单引用表中不再保留该曲目的记录
- **AND** 重新添加同路径曲目不会被视为重复项

### Requirement: 添加到歌单浮层数据同步

「添加到歌单」浮层 SHALL 在歌单列表加载完成后自动显示最新歌单列表并保持光标有效；浮层确认添加或从浮层新建歌单 SHALL 作用于打开浮层时选中的曲目，而非浮层打开后光标可能变化的其他曲目。

#### Scenario: 延迟加载歌单后可选

- **WHEN** 应用启动时歌单尚未加载，用户在曲库选中曲目后打开「添加到歌单」浮层，随后歌单加载完成
- **THEN** 浮层立即显示加载完成的歌单列表
- **AND** 用户可选择其中一个歌单并成功加入当前曲目

#### Scenario: 浮层打开后锁定目标曲目

- **WHEN** 用户在曲目 A 上打开「添加到歌单」浮层，之后把列表光标移动到曲目 B 并在浮层中确认某个歌单
- **THEN** 加入歌单的是曲目 A 而不是曲目 B

### Requirement: 删除歌单确认锁定目标

歌单删除确认浮层 SHALL 锁定打开确认时选中的歌单：浮层显示该歌单名称，确认动作删除该歌单；浮层打开期间歌单列表刷新或光标变化 SHALL NOT 改变删除目标；取消动作不删除任何歌单。

#### Scenario: 浮层打开后列表变化

- **WHEN** 用户在歌单 A 上触发 `playlist.delete` 打开确认浮层，随后歌单列表刷新使光标指向歌单 B，用户按 Enter 确认
- **THEN** 被删除的是歌单 A 而不是歌单 B
- **AND** 确认浮层显示的名称始终为歌单 A

#### Scenario: 取消删除

- **WHEN** 确认浮层显示时用户按 Esc
- **THEN** 没有任何歌单被删除且浮层关闭

### Requirement: 歌单列表翻页

歌单列表层 SHALL 支持通过 `nav.page_down` / `nav.page_up`（`PgDn / Ctrl+D`、`PgUp / Ctrl+U`）按一个视口高度在歌单间移动光标，与曲目列表、分组视图和队列浮层保持一致；空歌单列表时动作 SHALL 无效果。

#### Scenario: 向下翻页

- **WHEN** 歌单列表有多于一个视口高度的歌单且光标位于首项，用户触发 `nav.page_down`
- **THEN** 光标下移一个视口高度的歌单行数
- **AND** 选中行滚动文本同步为新选中的歌单

#### Scenario: 边界夹紧

- **WHEN** 歌单数量不足一个视口高度，用户触发 `nav.page_down` 或再对首项触发 `nav.page_up`
- **THEN** 光标分别夹紧到最后一个或第一个歌单

#### Scenario: 空歌单列表

- **WHEN** 歌单列表为空时用户触发 `nav.page_down` 或 `nav.page_up`
- **THEN** 列表状态不变且不报错

### Requirement: 歌单列表跑马灯宽度与计数列一致

歌单列表选中行的跑马灯可用宽度 SHALL 与 `renderPlaylistListLevel` 使用的中间列宽度一致（总内宽减去左侧图标列 2 与右侧计数列缓存宽度，计数列最小 4 列），使计数较宽时选中歌单名仍能完整滚动显示而不被截断或溢出。

#### Scenario: 宽计数列的跑马灯

- **WHEN** 歌单列表中存在曲目数使计数列缓存宽度大于 8（例如 1234 首），选中一个名称长度超过中间列宽的歌单并触发跑马灯 tick
- **THEN** 跑马灯按与渲染一致的中间列宽度滚动
- **AND** 选中行名称可完整滚动显示，不超出面板宽度

### Requirement: 歌单列表顺序稳定

歌单列表 SHALL 按创建时间升序排列，内置收藏歌单 SHALL 位于首位；创建时间相同（同一秒内创建或多个历史记录时间戳相等）时 SHALL 按插入顺序稳定排列，多次加载结果一致。

#### Scenario: 同秒创建顺序稳定

- **WHEN** 用户在同一秒内依次创建歌单 A、B、C，并多次加载歌单列表
- **THEN** 每次返回顺序均为 A、B、C
- **AND** 收藏歌单仍在列表首位

#### Scenario: 跨重启顺序不变

- **WHEN** 多个歌单的创建时间相同，用户重启应用后重新加载歌单列表
- **THEN** 歌单列表顺序与重启前一致
