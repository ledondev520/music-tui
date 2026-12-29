## Context

`textinput.Model.View` 在 `Width > 0` 且值宽超过 `Width` 时会调用 `handleOverflow` 调整 `offset/offsetRight`。`NewApp` 中 `searchInput`、`nameInput`、`addInput` 均未设置 Width（仅设置 CharLimit/Placeholder）。`renderSharedTrackList` / `renderPlaylistAddPanel` / `renderPlaylistListLevel` 先输出 `prompt + View()` 再 `clipToWidth`。

## Decisions

- 在渲染这些输入行前设置对应输入模型的 `Width`，按「内宽 - 行前缀宽度 - 光标 1 列」计算，下限 1：
  - 搜索行前缀 = `styleSearchPrompt.Render(iconSearch() + " ")` 的真实宽度（含图标与空格）；
  - 添加曲目搜索行同理；
  - 歌单命名行前缀 = `styleSearchPrompt.Render(prompt+": ")` 宽度。
- 不改动输入处理逻辑；不设置 Width 的其它地方（如设置编辑已自行设置）不受影响。
- 若设置 Width 导致空态 placeholder 文案在 golden 中变化（placeholderView 在 Width>0 时会按 Width 截断并补空格），接受新布局并重新生成 golden，同时在 CHANGELOG 说明。
