# Design

## 时长格式化

- 曲目行时长复用 `formatDuration`（`mm:ss`，负值夹紧为 0）；队列总时长新增 `formatQueueTotalDuration(d time.Duration) string`：`d >= 1h` 输出 `h:mm:ss`（分钟补零规则见实现），否则 `mm:ss`；`d <= 0` 返回空串。

## 列布局

- 参照最近播放/最常播放浮层的对齐列实现：在 `renderQueueOverlay` 开头遍历显示行计算 `timeColW`（忽略缺失曲目与 `Duration <= 0` 的曲目）；`timeW = timeColW + 2`；若 `numW + 2 + textW + timeW > innerW`（会挤压标题）则本行丢弃时长列，标题保持完整。
- 无任何行有有效时长时 `timeColW == 0`，渲染结果与旧行为逐字节一致（保护既有零时长测试与快照）。
- 时长列右对齐：行尾先补 `innerW - rowW` 空格，再补 `timeColW - len(label)` 空格；缺失曲目行补等量尾部空格保持对齐。

## 标题总时长

- 非搜索态标题行：标题（+过滤 chip）写入后，若总时长为正且 `strWidth(标题部分) + 2 + strWidth(label) <= innerW`，追加 `2+` 空格与 overlay0 颜色的 `T("queue_total_duration")`；放不下时丢弃总时长，不截断标题。

## 备选方案

- 只在底部提示行显示总时长：提示行由注册表生成，插入自定义文本会破坏提示生成规则；放在标题行右侧更接近播放器常见布局。
