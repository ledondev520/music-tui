## ADDED Requirements

### Requirement: 收听统计浮层专辑区块

收听统计浮层 SHALL 在最常播放艺术家区块之后渲染 `Top albums` 区块：按播放次数降序列出前 5 张专辑（编号行显示 `<专辑> · <艺术家>` 与播放次数），`/` 过滤时与汇总、每日统计、最常播放曲目与艺术家排行同步重算。区块行数 SHALL 计入浮层滚动行数，无排行时不渲染该区块。

#### Scenario: 渲染专辑区块

- **WHEN** 播放日志含 Miles 的专辑 Kind 曲目播放 2 次、Bill 的专辑 Portrait 曲目播放 1 次，用户按 `8`
- **THEN** 浮层在 `Top artists` 之后显示 `Top albums` 区块，Kind 行在 Portrait 行之前

#### Scenario: 过滤重算

- **WHEN** 用户在浮层按 `/` 输入 `s:bill`
- **THEN** `Top albums` 区块仅显示 Portrait 并去掉 Kind 行
