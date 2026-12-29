## Context

`renderCoverArt(data, maxW, maxH)` 只用 `image.Decode` 与纯计算；测试在内存中生成 `image.RGBA` 编码后的字节即可，无需外部图片。

## Goals / Non-Goals

- Goals：覆盖图片解码/缩放/半块渲染/尺寸边界；覆盖右侧歌词面板三条渲染分支。
- Non-Goals：不校验每个 ANSI 转义序列的 RGB 值（只校验结构：行数、可见宽度、半块字符数量）；不引入 golden 快照（保持测试稳定）。

## Decisions

- 用 `image.RGBA` 生成 4×4 棋盘图并 `png.Encode` 到 `bytes.Buffer`，断言 `renderCoverArt` 输出按 `\n` 切分后每行可见宽度等于 `maxW`（用 `ansi.StringWidth` 或 `auditANSI` 去色后 `strWidth`）。
- `renderMiniLyrics` 需要 `progressBar`、`mq*` 与 `W/H`；构造复用 `newGoldenApp(t)`（已有完整初始化）后设置 `rightMode = rightPanelLyrics` 与歌词状态。
- 纯文本滚动断言：直接调用 `renderLyricsPlain(w, h)`，比较不同 `framePlayback.position` 下渲染结果首行文本不同。

## Risks / Trade-offs

- 低风险：仅新增测试。
