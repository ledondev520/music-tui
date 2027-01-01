## ADDED Requirements

### Requirement: 收听统计浮层艺术家与专辑收藏标记

收听统计浮层的 Top artists 与 Top albums 区块行在收藏集合已加载时 SHALL 在行首显示与 Top tracks 相同的 2 列收藏标记列：该艺术家（清理后的艺术家名）的已加载曲目中任一为收藏则显示实心心形，否则留空；专辑按其艺术家与专辑组合判定；该列计入行宽与右对齐播放次数。收藏集合尚未加载时 SHALL NOT 显示该列且渲染与现状一致；触发 `library.like` 切换收藏后 SHALL 立即刷新对应区块标记而无需重开浮层。

#### Scenario: 常听艺术家与专辑显示收藏标记

- **WHEN** 收藏集合已加载且 Miles 的曲目之一在内置收藏中，用户打开收听统计浮层
- **THEN** Top artists 的 Miles 行与对应专辑行显示实心心形，未收藏的艺术家与专辑行留空
- **WHEN** 用户在该浮层触发 `library.like` 收藏某专辑的曲目
- **THEN** 对应专辑行与艺术家行的标记立即更新为实心心形
