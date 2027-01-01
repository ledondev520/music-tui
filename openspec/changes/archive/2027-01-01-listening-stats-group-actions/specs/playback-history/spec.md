## MODIFIED Requirements

### Requirement: 收听统计浮层

键位注册表 SHALL 在全局作用域把 `library.listening_stats` 绑定到 `8`；按下后 SHALL 打开收听统计浮层并异步加载追加播放日志的聚合：总播放次数、总收听时长、最繁忙 UTC 日期、按日期倒序的每日统计（日期、次数、时长）、播放次数最多的前 5 首曲目、最常播放艺术家、最常播放专辑与最常播放曲风区块。浮层 SHALL 支持 `j`/`k`/`g`/`G`/PageUp/PageDown 在 Top tracks、Top artists 与 Top albums 的可选中行间移动并滚动到可见位置（Top genres 行保持只读、不可选中）；`Enter`、`e`、`E` 作用于选中的最常播放曲目或选中组行，`Esc` 关闭；无播放记录时显示本地化空态且 footer 只保留关闭提示。聚合结果 SHALL 与 `--listening-stats` 一致。

#### Scenario: 打开收听统计浮层

- **WHEN** 播放日志含同一曲目两天内共 3 次播放，用户在主视图按 `8`
- **THEN** 打开收听统计浮层，显示总播放次数 3、最繁忙日期、两行按日期倒序的每日统计与前 5 首曲目

#### Scenario: 播放选中曲目

- **WHEN** 收听统计浮层打开，光标位于首行最常播放曲目，用户按 `Enter`
- **THEN** 播放该曲目且浮层关闭

#### Scenario: 可选中行跨区块导航

- **WHEN** 收听统计浮层打开，用户在 Top tracks 末行继续按 `j` 或按 `G`
- **THEN** 光标依次进入 Top artists 与 Top albums 行并在最后一个专辑行停止，Top genres 行不可选中

#### Scenario: 空日志

- **WHEN** 播放日志为空时按 `8`
- **THEN** 浮层显示本地化空态文案，`Esc` 可关闭

## ADDED Requirements

### Requirement: 收听统计浮层艺术家与专辑组行操作

收听统计浮层选中艺术家或专辑组行时，`Enter` SHALL 以该组全部已加载曲目替换当前曲目列表并播放首曲、关闭浮层；`e` / `E` SHALL 将该组尚未入队的曲目追加队尾 / 下一首播放（全部已在队列时提示无新增，新增批次纳入 5 秒 `queue.undo_clear` 撤销）；`w` SHALL 导出该组已加载曲目为 M3U（专辑组名 `<艺术家> - <专辑>`，艺术家组名 `<艺术家>`）；`a` SHALL 打开加入歌单浮层并把该组曲目作为目标；`i` SHALL 打开该组首曲的曲目信息；`L` SHALL 在组内任一成员已收藏时移出该组全部已收藏成员，否则把未收藏成员全部加入收藏并即时刷新收藏标记。组内曲目 SHALL 按与聚合排行一致的清理后艺术家名与专辑名分组（大小写不敏感）并从当前曲库解析；操作后浮层保持打开且当前统计不变（`Enter` 除外）。

#### Scenario: 组行播放

- **WHEN** 光标位于 Top artists 的 Miles 行且该组有两首已加载曲目，用户按 `Enter`
- **THEN** 浮层关闭，本地曲目列表变为 Miles 的两首曲目并从首曲播放

#### Scenario: 组行整批入队与撤销

- **WHEN** 队列为空，光标位于 Top albums 的 Kind · Miles 行，用户按 `e`
- **THEN** 该专辑已加载曲目加入队尾且状态栏显示整组入队提示
- **WHEN** 用户打开队列浮层按 `u`
- **THEN** 队列恢复为空且整批撤销完成

#### Scenario: 组行导出与加入歌单

- **WHEN** 光标位于艺术家组行，用户按 `w`
- **THEN** 状态栏报告导出路径且 M3U 文件包含该组已加载曲目
- **WHEN** 用户按 `a`
- **THEN** 打开加入歌单浮层且目标为该组全部曲目

#### Scenario: 组行整组收藏切换

- **WHEN** 收藏集合含 Miles 组的一首曲目，光标位于 Miles 组行，用户按 `L`
- **THEN** Miles 组已收藏的成员移出收藏且组行心形标记消失
- **WHEN** 组内无成员收藏时按 `L`
- **THEN** 该组全部曲目加入收藏且组行心形标记出现

#### Scenario: 组行曲目信息

- **WHEN** 光标位于 Top albums 的 Kind · Miles 行，用户按 `i`
- **THEN** 曲目信息浮层打开且目标为该组首曲
