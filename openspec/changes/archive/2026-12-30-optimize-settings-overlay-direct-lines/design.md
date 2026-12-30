## Design

- 先算出各标签填充后的可见文本（`T(...) + spaces`）与值文本，与当前相同的
  可见内容；然后按 profile：
  - TrueColor：写 `"  "` + `writeStyledOpen(labelFg, labelBg, true)` + 标签
    + reset + `"  "` + `writeStyledOpen(text, valBg, false)` + 值 + reset；
    活动行外面再包一层 surface0 背景并把整行 pad 到 lineW（与当前
    `settingsRowLine` 输出逐字节一致：行内容段包裹 open+reset，随后填充段
    再次 open+reset）。
  - Ascii：纯文本行，活动行无 SGR。
  - 其他 profile：保留当前 `settingsLabel/settingsValue/settingsRowLine` 路径。
- 固定行：
  - title：TrueColor `writeStyledOpen(mauve,bold)`+"  "+T+reset；Ascii 纯文本。
  - topDiv：直接复用 `dividerRow(lineW, overlay0)`（已有缓存！当前却用
    `ansiStyled(strings.Repeat("─", lineW), ...)` 每帧重建，直接换用缓存行）。
  - sectionLabel：已是直写，保留。
  - reloadHint：`"  "` + chip + 样式化 `" "+hint`。
  - optsHint/optsEx：styled `"  "+T(...)`。
- 活动行背景包裹顺序：当前 `buildFieldLine` 生成 `sp+label+sp+value`，其中
  `sp` 是 surface0 空格，`label` 自带 mauve+surface0（active 时），`value`
  自带 text+surface0（active 时），然后 `settingsRowLine` 在最外层包裹
  surface0 背景并重置后再补 background padding 段。直写需要精确复制这一串
  嵌套 SGR。为降低风险：保留 `settingsRowLine(line, lineW)` 对活动行的调用，
  只把外层的 `sp+label+sp+value` 拼接用在 builder 中构造，减少一次
  `ansiStyled` 与重复 `strWidth`？——注意 `settingsRowLine` 内部会再测宽。
  更好的做法：活动行只出现一行，成本可控；主要收益来自非活动标签/值和固定行。
- 因此直接收益点：固定行（title、topDiv 缓存、optsHint、optsEx、reloadHint），
  以及 4 个非活动标签 + 5 个值在 TrueColor/Ascii 下直写。

## Risks

- 字节级一致：需要与现有 golden `settings` 快照比对（不同 profile 的测试
  已覆盖 TrueColor/Ascii/256）。若不一致，修正段顺序或回退。
