## 决策

在 `renderActiveLyricLine` 与 `renderBrowseCursorLine` 中计算 `ruleLen` 时把 `maxTextW` 夹紧为 `min(maxTextW, w-2*lyricRuleMargin-2*lyricRuleGap)`（不足 0 时取 0）。这样超长歌词行不再让规则宽度变负，`ruleLen >= 2` 时仍按相同视觉结构渲染；文本本身此前已由调用方按 `w` 截断。

## 备选方案

- 不截断装饰行而在渲染时重新计算每行的文本宽度：会破坏“所有行共享同一规则宽度”的稳定性且改动更大。

## 取舍

夹紧 `maxTextW` 只影响超宽行，现有正常歌词输出不变。
