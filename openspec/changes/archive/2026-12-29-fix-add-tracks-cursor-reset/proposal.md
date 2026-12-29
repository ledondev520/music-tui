## Why

歌单内联「添加曲目」面板中，在输入框内按左右方向键、Home/End 或 Ctrl+A 等移动文本光标（查询词未改变）时，结果列表光标会被重置到首项，导致用户选好的曲目丢失。

## What Changes

- `forwardToInput` 的 `scopeInputAddTracks` 分支仅在输入值实际改变时才将 `addCursor` 重置为 0。
- 更新 library-browsing 规格：添加曲目面板在查询未改变时不重置结果光标。
