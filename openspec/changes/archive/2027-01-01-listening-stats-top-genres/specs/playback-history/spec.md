## ADDED Requirements

### Requirement: 收听统计浮层曲风区块

收听统计浮层 SHALL 在最常播放专辑区块之后渲染 `Top genres` 区块：按播放次数降序列出前 5 个曲风（编号行显示曲风名与播放次数），`/` 过滤与 `d` 时间窗口切换时与汇总、每日统计、曲风排行同步重算。区块行数 SHALL 计入浮层滚动行数，无排行时不渲染该区块。

#### Scenario: 渲染曲风区块

- **WHEN** 播放日志含曲风为 Jazz 的曲目播放 2 次、曲风为 Rock 的曲目播放 1 次，用户按 `8`
- **THEN** 浮层在 `Top albums` 之后显示 `Top genres` 区块，Jazz 行在 Rock 行之前

#### Scenario: 过滤重算

- **WHEN** 用户在浮层按 `/` 输入仅匹配 Rock 曲目的查询
- **THEN** `Top genres` 区块仅显示 Rock 并去掉 Jazz 行，浮层总行数随之更新
