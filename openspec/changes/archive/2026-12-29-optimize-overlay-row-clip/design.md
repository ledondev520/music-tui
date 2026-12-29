## Context

`clipRow` 在每次浮层渲染中对标题行、每个可见 body 行与 hint 行调用 `lipgloss.NewStyle().MaxWidth(innerW).Render(s)`。lipgloss 的 `Style.Render` 需要解析样式、处理换行与制表符、并在超宽时裁剪。

## Decisions

- 快路径判定：`!strings.ContainsAny(s, "\n\t\r") && strWidth(s) <= innerW` → 返回 `s`。含控制/换行字符时保留原路径，以确保与 MaxWidth 对多行/制表符的行为一致；超宽时仍走原路径保证 ANSI 感知截断。
- `strWidth` 已是 ASCII 快路径，开销远低于一次 lipgloss Render。

## Risks

- 输出等价性由现有浮层宽度测试与 golden 用例覆盖；新增单测验证快路径与 `clipStyle.Render` 输出相同。
