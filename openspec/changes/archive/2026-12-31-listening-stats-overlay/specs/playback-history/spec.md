## ADDED Requirements

### Requirement: 收听统计浮层

键位注册表 SHALL 在全局作用域把 `library.listening_stats` 绑定到 `8`；按下后 SHALL 打开收听统计浮层并异步加载追加播放日志的聚合：总播放次数、总收听时长、最繁忙 UTC 日期、按日期倒序的每日统计（日期、次数、时长）与播放次数最多的前 5 首曲目。浮层 SHALL 支持 `j`/`k`/`g`/`G`/PageUp/PageDown 导航、`Enter` 播放选中的最常播放曲目并关闭、`e` 加入队尾、`E` 加入下一首、`Esc` 关闭；无播放记录时显示本地化空态且 footer 只保留关闭提示。聚合结果 SHALL 与 `--listening-stats` 一致。

#### Scenario: 打开收听统计浮层

- **WHEN** 播放日志含同一曲目两天内共 3 次播放，用户在主视图按 `8`
- **THEN** 打开收听统计浮层，显示总播放次数 3、最繁忙日期、两行按日期倒序的每日统计与前 5 首曲目

#### Scenario: 播放选中曲目

- **WHEN** 收听统计浮层打开，光标位于首行最常播放曲目，用户按 `Enter`
- **THEN** 播放该曲目且浮层关闭

#### Scenario: 空日志

- **WHEN** 播放日志为空时按 `8`
- **THEN** 浮层显示本地化空态文案，`Esc` 可关闭
