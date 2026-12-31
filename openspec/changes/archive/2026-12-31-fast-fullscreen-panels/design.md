## Context

全屏视图由左面板（`renderFullPlayer`）、可选右面板（`renderFullLyrics`）与状态栏组成。上一轮 `fast-join-and-panel-widths` 已为普通视图引入 `panelBlock` 几何模型、`renderCenteredPanelBorder` 与 `joinPanelBlocks`。

## Goals / Non-Goals

- 全屏视图帧拼装跳过重复 `strWidth` 扫描；输出字节与现有实现完全一致。
- 不改键位、布局尺寸、歌词渲染、状态栏。

## Decisions

- 新增 `renderFullPlayerBlock() panelBlock`：内容为 `buildFullPlayerContent`（已居中）经 `renderPanelBorderBlock`；或对 `centerBlock` 输入调用 `renderCenteredPanelBorder`。须保证与 `renderPanelBorder(content, innerW, innerH)` 完全一致；测试覆盖示例帧（有无歌词、有无当前曲目、TrueColor/Ascii 配置、窄终端）。
- 新增 `renderFullLyricsBlock() panelBlock`：同理，`renderPanelBorderBlock` 直接作用于已构造的 content（内容本身已是最终内部行，不需再居中），转发 `renderPanelBorder` 等价。
- `renderFullscreen`：
  - 若 `fullLyricsVisible()` 则 `joinPanelBlocks(left, right)`（ok 时必须 `width == a.W`），否则 `left.text`。
  - body 行数已知时若 `topPad == 0` 且状态栏行宽 ≤ `a.W` 且宽度已满 `a.W`，直接拼接并 `frameWidthSafe = true`，跳过 `blockLinesWidth`。
  - 否则回退原 `joinVerticalLeft` 路径。
- 左面板内容 `buildFullPlayerContent` 已调用 `centerBlock(content, w, h)`，因此可直接 `renderPanelBorderBlock`；与 `renderCenteredPanelBorder` 等价由测试覆盖。
- 保留 `renderFullPlayer` / `renderFullLyrics` 字符串返回包装供既有测试调用。
