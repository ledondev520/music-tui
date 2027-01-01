## ADDED Requirements

### Requirement: 收听统计浮层星期分布区块

收听统计浮层 SHALL 在每日统计行之后、`Top tracks` 之前渲染 `By weekday` 区块：标题行加每个有播放的星期一行（周一至周日顺序，显示本地化星期名、播放次数与时长）；无任何星期播放时不渲染该区块；`/` 过滤时与摘要、每日统计与排行同步重算；区块行数 SHALL 计入浮层滚动行数。

#### Scenario: 渲染星期区块

- **WHEN** 播放日志在周三与周四各有播放，用户按 `8`
- **THEN** 浮层在每日统计行之后、`Top tracks` 之前显示 `By weekday` 区块，含 `Wed` 与 `Thu` 两行且无 `Mon` 行

#### Scenario: 过滤后重算

- **WHEN** 用户在浮层按 `/` 输入 `s:bill`（仅周四匹配）
- **THEN** `By weekday` 区块只剩 `Thu` 行
