# Design

## 直接写入面板 builder

- 现状：每行先写入局部 `rb`（TrueColor/Ascii 后在 `sb` 追加以 `rb.String()`，ANSI256/ANSI 则用 `ansiStyled(line, …)`）。`rb.Reset()` 将 `strings.Builder` 的缓冲区清空并丢弃容量，使每行从 0 开始多次扩容。
- 方案：把行内容写入抽为闭包 `writeRow(b *strings.Builder, ...)`；TrueColor 与 Ascii 传入 `&sb`，其他颜色配置传入复用的局部 `rb` 并在其后按原逻辑 `ansiStyled`。因两者最终输出序列完全相同（TrueColor 原本就是 `rb` 内容拼到 `sb`；Ascii 原本也是 `rb.String()` 拼到 `sb`），无需改动任何 SGR 顺序。

## writeFitWidthLeftRow 无分配截断

- `rw > w` 时原先构造 `p []byte` → `string(p)` → `fitWidthLeft`。新增快速路径：若 `p` 全部为可打印 ASCII 且 `w >= 1`，用 `b.Write(p[:w-1])`（`strings.Builder` 的 `Write([]byte)` 直接追加字节，无分配）后 `b.WriteString("…")`；`w == 1` 时只写 `"…"`。非 ASCII 或含控制字符仍走原 `fitWidthLeft(string(p), w)` 路径以保证语义一致。

## 验证

- 运行全部 golden 与 `BenchmarkRenderPlaylistListLevel -benchmem` 对比 allocs/op；预期分配显著下降且字节输出不变。
