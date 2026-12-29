## Why

终端宽度极窄（约 1–13 列）时，主视图渲染会因为负宽度导致 `strings.Repeat` panic（`renderSharedTrackList` 分隔线、`centeredGradientText` 全屏标题）或固定 chrome（标签栏、状态栏、面板边框）超出终端宽度；完整度极高的宽度约束此前只覆盖了浮层与全屏视图。

## What Changes

- 布局辅助 `trackListInnerW` / `miniPlayerW` 夹紧到至少 1 列，`renderSharedTrackList` 守卫 `innerW` / `innerH`，`centeredGradientText` 对负 padding 夹紧为 0，全屏与迷你播放器进度条宽度不低于 0。
- 顶层 `render` 增加兜底裁剪 `clipToTerminal`：所有渲染行截断到当前终端宽度，正常宽度下输出不变。
- 更新 app-shell 规格：窄终端主视图渲染不 panic 且可见行宽不超过终端宽度。
