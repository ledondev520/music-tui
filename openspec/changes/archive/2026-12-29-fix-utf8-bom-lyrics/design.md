## Context

`strings.TrimSpace` 不把 `U+FEFF` 视为空白（Go `unicode.IsSpace` 未包含 BOM），因此 `TrimSpace("\ufeff[00:01]x")` 保留 BOM。

## Decisions

- 在 `parseLRCReader` 与 `parseSRT` 中使用 `first := true` 标记，仅对第一行调用 `stripUTF8BOM`；避免误删正文中的零宽不换行空格。
- 备选：用 `bufio.Scanner` 自定义 `Split` 处理——过度复杂；全局 `strings.TrimPrefix(line, "\ufeff")` 每行执行也简单，但语义上 BOM 只应出现在文件开头，使用首行标记更精确。
- 同时为 `ParseLRCString` 与在线响应的 LRC 字符串提供 BOM 容忍（共用 parseLRCReader 已覆盖）。

## Risks / Trade-offs

- 无。
