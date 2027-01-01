## MODIFIED Requirements

### Requirement: 收听统计浮层

键位注册表 SHALL 在全局作用域把 `library.listening_stats` 绑定到 `8`；按下后 SHALL 打开收听统计浮层并异步加载追加播放日志的聚合：总播放次数、总收听时长、最繁忙 UTC 日期、按日期倒序的每日统计（日期、次数、时长）、播放次数最多的前 5 首曲目、最常播放艺术家、最常播放专辑与最常播放曲风区块。浮层 SHALL 支持 `j`/`k`/`g`/`G`/PageUp/PageDown 在 Top tracks、Top artists、Top albums 与 Top genres 的可选中行间移动并滚动到可见位置；`Enter`、`e`、`E` 作用于选中的最常播放曲目或选中组行，`Esc` 关闭；无播放记录时显示本地化空态且 footer 只保留关闭提示。聚合结果 SHALL 与 `--listening-stats` 一致。

#### Scenario: 打开收听统计浮层

- **WHEN** 播放日志含同一曲目两天内共 3 次播放，用户在主视图按 `8`
- **THEN** 打开收听统计浮层，显示总播放次数 3、最繁忙日期、两行按日期倒序的每日统计与前 5 首曲目

#### Scenario: 播放选中曲目

- **WHEN** 收听统计浮层打开，光标位于首行最常播放曲目，用户按 `Enter`
- **THEN** 播放该曲目且浮层关闭

#### Scenario: 可选中行跨区块导航

- **WHEN** 收听统计浮层打开，用户在 Top tracks 末行继续按 `j` 或按 `G`
- **THEN** 光标依次进入 Top artists、Top albums 与 Top genres 行并在最后一个曲风行停止

#### Scenario: 空日志

- **WHEN** 播放日志为空时按 `8`
- **THEN** 浮层显示本地化空态文案，`Esc` 可关闭

#### Scenario: 曲风组行操作

- **WHEN** 光标位于 Top genres 的 Jazz 行且该曲风有两首已加载曲目，用户按 `Enter`
- **THEN** 浮层关闭，本地曲目列表变为 Jazz 的两首曲目并从首曲播放
- **WHEN** 光标位于曲风行时按 `w`、`e`、`L`
- **THEN** 分别导出该曲风 M3U、整组入队（5 秒可 `u` 撤销）与整组收藏切换
