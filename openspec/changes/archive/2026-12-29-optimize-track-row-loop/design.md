## Context

`truncate(s, maxW)` 内部先 `strWidth(s)` 判断是否超宽；`padRight(s, targetW)` 又 `strWidth(s)` 一次，随后 `strings.Repeat` 拼接。每行对同一字符串测量 2 次；右侧列 `padLeft(truncate(...))` 同理。`trackRightColW` 只依赖 `innerW`、`leftFixW` 与缓存的 `trackRightColMaxW`，在整个循环中不变。

## Decisions

- `fitWidth(s, w)`：若 `strWidth(s) > w`，使用 `truncate` 截断（保留省略号语义）后返回（截断结果宽度恰为 w，无需再补齐）；否则补空格到 w。这样一次测量覆盖常见情况（不截断的短文本只测一次）。
- `fitWidthLeft(s, w)` 对称：超宽截断，否则前导补空格。
- `formatDuration`：手写两位补零写入固定 `[5]byte` 字符串，`formatDuration(d)` 结果与 `fmt.Sprintf("%02d:%02d", ...)` 完全一致（负时长先夹到 0）。
- 右列宽度、midAvail 在循环外计算一次。

## Alternatives

- 缓存格式化后的时长/右列文本：需随曲目变更维护缓存，收益有限，放弃。

## Risks

- 截断后宽度不等于 w 的极端情况（`w==1` 返回 `"…"` 宽度 1 正好；`w<=0` 返回空串后 padRight 会补 w 个空格）需保持旧组合语义：`fitWidth` 在 `w<=0` 时返回 `padRight("", w)`? 旧语义 `truncate(s, w<=0)=""` 然后 `padRight("", w)` 中 `strWidth("")=0 >= w`（w<=0 时 0>=w 成立）返回 `""`。因此 `w<=0` 返回 `""`。与旧一致。
